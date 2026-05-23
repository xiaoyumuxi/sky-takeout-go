//go:build integration

package tests

import (
	"encoding/json"
	"net/http/httptest"
	"sky-takeout-go/internal/test"
	"testing"
)

func TestDishCRUD(t *testing.T) {
	r := test.GetRouter()
	token := loginAdmin()

	// Clean up stale data from previous failed runs
	cleanupTestDishAndCategory(r, token, "测试菜品", "测试菜品分类")
	cleanupTestDishAndCategory(r, token, "测试菜品已修改", "测试菜品分类")

	// First create a category for the dish
	catBody := map[string]interface{}{"name": "测试菜品分类", "type": 1, "sort": 99}
	catReq := test.NewJSONRequest("POST", "/admin/category", catBody, token)
	catRec := httptest.NewRecorder()
	r.ServeHTTP(catRec, catReq)

	var categoryID int64
	pageReq := test.NewJSONRequest("GET", "/admin/category/page?name=测试菜品分类&page=1&pageSize=5", nil, token)
	pageRec := httptest.NewRecorder()
	r.ServeHTTP(pageRec, pageReq)
	var resp apiResponse
	jsonDecode(pageRec, &resp)
	var pageData struct {
		Records []struct {
			ID int64 `json:"id"`
		} `json:"records"`
	}
	json.Unmarshal(resp.Data, &pageData)
	if len(pageData.Records) > 0 {
		categoryID = pageData.Records[0].ID
	}

	var dishID int64

	t.Run("save dish with flavors", func(t *testing.T) {
		body := map[string]interface{}{
			"name":       "测试菜品",
			"categoryId": categoryID,
			"price":      28.5,
			"pic":        "http://example.com/test.jpg",
			"detail":     "测试描述",
			"status":     1,
			"flavors": []map[string]interface{}{
				{"name": "辣度", "list": "[\"不辣\",\"微辣\"]"},
			},
		}
		req := test.NewJSONRequest("POST", "/admin/dish", body, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("save failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("page query dishes", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/dish/page?name=测试菜品&page=1&pageSize=5", nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("page failed, code: %d, message: %s", resp.Code, resp.Message)
		}

		var pd struct {
			Records []struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
			} `json:"records"`
		}
		json.Unmarshal(resp.Data, &pd)
		for _, r := range pd.Records {
			if r.Name == "测试菜品" {
				dishID = r.ID
				break
			}
		}
		if dishID == 0 {
			t.Fatal("dish not found")
		}
	})

	t.Run("get dish by id", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/dish/"+itoa(dishID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("get failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("list dishes by category", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/dish/list?categoryId="+itoa(categoryID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("list failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("update dish", func(t *testing.T) {
		body := map[string]interface{}{
			"id":         dishID,
			"name":       "测试菜品已修改",
			"categoryId": categoryID,
			"price":      35.0,
			"pic":        "http://example.com/updated.jpg",
			"detail":     "修改后描述",
			"status":     1,
			"flavors": []map[string]interface{}{
				{"name": "辣度", "list": "[\"不辣\",\"微辣\",\"中辣\"]"},
			},
		}
		req := test.NewJSONRequest("PUT", "/admin/dish", body, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("update failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("toggle dish status", func(t *testing.T) {
		req := test.NewJSONRequest("PUT", "/admin/dish/status/"+itoa(dishID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("toggle failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("delete dish", func(t *testing.T) {
		req := test.NewJSONRequest("DELETE", "/admin/dish?ids="+itoa(dishID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("delete failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	// Cleanup category
	delReq := test.NewJSONRequest("DELETE", "/admin/category/"+itoa(categoryID), nil, token)
	delRec := httptest.NewRecorder()
	r.ServeHTTP(delRec, delReq)
}
