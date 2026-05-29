package test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"

	"sky-takeout-go/internal/platform/config"
	"sky-takeout-go/internal/platform/database"
	"sky-takeout-go/internal/server"

	"github.com/gin-gonic/gin"
)

var (
	testEngine *gin.Engine
	once       sync.Once
)

func init() {
	gin.SetMode(gin.TestMode)
}

// GetRouter 构建并复用一个连接真实 PostgreSQL/Redis 的测试引擎。
func GetRouter() *gin.Engine {
	once.Do(func() {
		cfg := config.Load()

		db, err := database.NewPostgres(cfg)
		if err != nil {
			panic(err)
		}
		rdb, err := database.NewRedis(context.Background(), cfg)
		if err != nil {
			panic(err)
		}

		srv, err := server.New(cfg, db, rdb)
		if err != nil {
			panic(err)
		}
		testEngine = srv.Engine()
	})
	return testEngine
}

// NewJSONRequest 构造带 JSON body 的测试请求。
func NewJSONRequest(method, path string, body any, token string) *http.Request {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

// LoginAdmin 以默认管理员登录并返回 token。
func LoginAdmin() (string, error) {
	loginBody := map[string]string{"username": "admin", "password": "123456"}
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(loginBody)
	req := httptest.NewRequest("POST", "/admin/employee/login", &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	GetRouter().ServeHTTP(rec, req)

	var resp struct {
		Code int `json:"code"`
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Code != 1 {
		var respMap map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &respMap)
		msg, _ := respMap["msg"].(string)
		panic("admin login failed: " + msg)
	}
	return resp.Data.Token, nil
}
