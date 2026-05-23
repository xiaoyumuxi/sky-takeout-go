//go:build integration

package tests

import (
	"encoding/json"
	"net/http/httptest"
	"sky-takeout-go/internal/test"
	"testing"
)

func TestCategoryCRUD(t *testing.T) {
	r := test.GetRouter()
	token := loginAdmin()

	// Clean up stale data from previous failed runs
	cleanupTestDishAndCategory(r, token, "", "测试分类123")

	var categoryID int64

	t.Run("save category", func(t *testing.T) {
		body := map[string]interface{}{
			"name": "测试分类123",
			"type": 1,
			"sort": 100,
		}
		req := test.NewJSONRequest("POST", "/admin/category", body, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		var resp apiResponse
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("save failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("page query", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/category/page?name=测试分类123&type=1&page=1&pageSize=5", nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		var resp apiResponse
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("page failed, code: %d, message: %s", resp.Code, resp.Message)
		}

		var pageData struct {
			Records []struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
			} `json:"records"`
		}
		json.Unmarshal(resp.Data, &pageData)
		for _, r := range pageData.Records {
			if r.Name == "测试分类123" {
				categoryID = r.ID
				break
			}
		}
		if categoryID == 0 {
			t.Fatal("category not found")
		}
	})

	t.Run("get by id", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/category/"+itoa(categoryID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		var resp apiResponse
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("get failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("list by type", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/category/list?type=1", nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		var resp apiResponse
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("list failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("update category", func(t *testing.T) {
		body := map[string]interface{}{
			"id":   categoryID,
			"name": "测试分类已修改",
			"type": 1,
			"sort": 200,
		}
		req := test.NewJSONRequest("PUT", "/admin/category", body, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		var resp apiResponse
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("update failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("toggle status", func(t *testing.T) {
		req := test.NewJSONRequest("PUT", "/admin/category/status/"+itoa(categoryID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		var resp apiResponse
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("toggle failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("delete category", func(t *testing.T) {
		req := test.NewJSONRequest("DELETE", "/admin/category/"+itoa(categoryID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		var resp apiResponse
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("delete failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})
}
