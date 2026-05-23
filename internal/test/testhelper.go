package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"

	"sky-takeout-go/internal/router"

	"github.com/gin-gonic/gin"
)

var (
	testRouter *gin.Engine
	once       sync.Once
)

func init() {
	gin.SetMode(gin.TestMode)
}

func GetRouter() *gin.Engine {
	once.Do(func() {
		testRouter = router.SetupRouter()
	})
	return testRouter
}

func NewJSONRequest(method, path string, body interface{}, token string) *http.Request {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func ParseBody(rec *httptest.ResponseRecorder) map[string]interface{} {
	var result map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &result)
	return result
}

func LoginAdmin() (string, error) {
	loginBody := map[string]string{
		"username": "admin",
		"password": "123456",
	}
	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(loginBody)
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
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Code != 1 {
		msg := ""
		var respMap map[string]interface{}
		json.Unmarshal(rec.Body.Bytes(), &respMap)
		if m, ok := respMap["message"]; ok {
			msg = m.(string)
		}
		panic("admin login failed: " + msg)
	}
	return resp.Data.Token, nil
}
