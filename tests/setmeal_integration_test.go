//go:build integration

package tests

import (
	"encoding/json"
	"net/http/httptest"
	"sky-takeout-go/internal/test"
	"testing"
)

func TestSetmealCRUD(t *testing.T) {
	r := test.GetRouter()
	token := loginAdmin()

	// Clean up stale data from previous failed runs
	cleanupTestData(r, token, "测试套餐", "测试套餐菜品", "测试套餐分类")
	cleanupTestData(r, token, "", "测试套餐菜品", "测试搭配菜品分类")

	// Create setmeal category (type=2)
	setmealCatBody := map[string]interface{}{"name": "测试套餐分类", "type": 2, "sort": 99}
	setmealCatReq := test.NewJSONRequest("POST", "/admin/category", setmealCatBody, token)
	setmealCatRec := httptest.NewRecorder()
	r.ServeHTTP(setmealCatRec, setmealCatReq)

	var setmealCategoryID int64
	catPageReq := test.NewJSONRequest("GET", "/admin/category/page?name=测试套餐分类&page=1&pageSize=5", nil, token)
	catPageRec := httptest.NewRecorder()
	r.ServeHTTP(catPageRec, catPageReq)
	var resp apiResponse
	jsonDecode(catPageRec, &resp)
	var cp struct {
		Records []struct {
			ID int64 `json:"id"`
		} `json:"records"`
	}
	json.Unmarshal(resp.Data, &cp)
	if len(cp.Records) > 0 {
		setmealCategoryID = cp.Records[0].ID
	}

	// Create dish category (type=1) and dish
	dishCatBody := map[string]interface{}{"name": "测试搭配菜品分类", "type": 1, "sort": 99}
	dishCatReq := test.NewJSONRequest("POST", "/admin/category", dishCatBody, token)
	dishCatRec := httptest.NewRecorder()
	r.ServeHTTP(dishCatRec, dishCatReq)

	var dishCategoryID int64
	dishCatPageReq := test.NewJSONRequest("GET", "/admin/category/page?name=测试搭配菜品分类&page=1&pageSize=5", nil, token)
	dishCatPageRec := httptest.NewRecorder()
	r.ServeHTTP(dishCatPageRec, dishCatPageReq)
	jsonDecode(dishCatPageRec, &resp)
	var dcp struct {
		Records []struct {
			ID int64 `json:"id"`
		} `json:"records"`
	}
	json.Unmarshal(resp.Data, &dcp)
	if len(dcp.Records) > 0 {
		dishCategoryID = dcp.Records[0].ID
	}

	dishBody := map[string]interface{}{
		"name":       "测试套餐菜品",
		"categoryId": dishCategoryID,
		"price":      20.0,
		"pic":        "http://example.com/dish.jpg",
		"detail":     "测试套餐菜品描述",
		"status":     1,
	}
	dishReq := test.NewJSONRequest("POST", "/admin/dish", dishBody, token)
	dishRec := httptest.NewRecorder()
	r.ServeHTTP(dishRec, dishReq)
	jsonDecode(dishRec, &resp)
	if resp.Code != 1 {
		t.Fatalf("create dish failed, code: %d, message: %s", resp.Code, resp.Message)
	}

	var dishID int64
	dishPageReq := test.NewJSONRequest("GET", "/admin/dish/page?name=测试套餐菜品&page=1&pageSize=5", nil, token)
	dishPageRec := httptest.NewRecorder()
	r.ServeHTTP(dishPageRec, dishPageReq)
	jsonDecode(dishPageRec, &resp)
	var dp struct {
		Records []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"records"`
	}
	json.Unmarshal(resp.Data, &dp)
	for _, r := range dp.Records {
		if r.Name == "测试套餐菜品" {
			dishID = r.ID
			break
		}
	}

	var setmealID int64

	t.Run("save setmeal", func(t *testing.T) {
		body := map[string]interface{}{
			"name":       "测试套餐",
			"categoryId": setmealCategoryID,
			"price":      39.9,
			"pic":        "http://example.com/setmeal.jpg",
			"detail":     "套餐描述",
			"status":     1,
			"setmealDishes": []map[string]interface{}{
				{"dishId": dishID, "name": "测试套餐菜品", "price": 20.0, "copies": 1},
			},
		}
		req := test.NewJSONRequest("POST", "/admin/setmeal", body, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("save failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("page query setmeal", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/setmeal/page?name=测试套餐&page=1&pageSize=5", nil, token)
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
			if r.Name == "测试套餐" {
				setmealID = r.ID
				break
			}
		}
		if setmealID == 0 {
			t.Fatal("setmeal not found")
		}
	})

	t.Run("get setmeal by id", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/setmeal/"+itoa(setmealID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("get failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("list setmeal by category", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/setmeal/list?categoryId="+itoa(setmealCategoryID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("list failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("toggle setmeal status", func(t *testing.T) {
		req := test.NewJSONRequest("PUT", "/admin/setmeal/status/"+itoa(setmealID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("toggle failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("delete setmeal", func(t *testing.T) {
		req := test.NewJSONRequest("DELETE", "/admin/setmeal?ids="+itoa(setmealID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("delete failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	// Cleanup dish and categories
	delDishReq := test.NewJSONRequest("DELETE", "/admin/dish?ids="+itoa(dishID), nil, token)
	delDishRec := httptest.NewRecorder()
	r.ServeHTTP(delDishRec, delDishReq)
	delCatReq := test.NewJSONRequest("DELETE", "/admin/category/"+itoa(setmealCategoryID), nil, token)
	delCatRec := httptest.NewRecorder()
	r.ServeHTTP(delCatRec, delCatReq)
	delDishCatReq := test.NewJSONRequest("DELETE", "/admin/category/"+itoa(dishCategoryID), nil, token)
	delDishCatRec := httptest.NewRecorder()
	r.ServeHTTP(delDishCatRec, delDishCatReq)
}
