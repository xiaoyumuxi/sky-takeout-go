//go:build integration

package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sky-takeout-go/internal/test"
	"testing"
)

func itoa(id int64) string { return fmt.Sprintf("%d", id) }

type apiResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func loginAdmin() string {
	token, err := test.LoginAdmin()
	if err != nil {
		panic("admin login failed")
	}
	return token
}

func jsonDecode(rec *httptest.ResponseRecorder, target interface{}) error {
	return json.Unmarshal(rec.Body.Bytes(), target)
}

// cleanupTestData deletes any existing test setmeals, dishes, and categories by name.
// Call this at the start of tests that use fixed names to prevent stale-data conflicts.
func cleanupTestData(r http.Handler, token, setmealName, dishName, categoryName string) {
	var resp apiResponse

	// 1. Delete setmeal by name (cascades to setmeal_dish, unblocking dish delete)
	if setmealName != "" {
		setmealPageReq := test.NewJSONRequest("GET", "/admin/setmeal/page?name="+setmealName+"&page=1&pageSize=10", nil, token)
		setmealPageRec := httptest.NewRecorder()
		r.ServeHTTP(setmealPageRec, setmealPageReq)
		json.Unmarshal(setmealPageRec.Body.Bytes(), &resp)
		var sp struct {
			Records []struct {
				ID     int64  `json:"id"`
				Name   string `json:"name"`
				Status int    `json:"status"`
			} `json:"records"`
		}
		json.Unmarshal(resp.Data, &sp)
		for _, s := range sp.Records {
			if s.Name == setmealName {
				// Toggle status off first if on
				if s.Status == 1 {
					toggleReq := test.NewJSONRequest("PUT", "/admin/setmeal/status/"+itoa(s.ID), nil, token)
					toggleRec := httptest.NewRecorder()
					r.ServeHTTP(toggleRec, toggleReq)
				}
				delReq := test.NewJSONRequest("DELETE", "/admin/setmeal?ids="+itoa(s.ID), nil, token)
				delRec := httptest.NewRecorder()
				r.ServeHTTP(delRec, delReq)
			}
		}
	}

	// 2. Delete dish by name (toggle status off first if needed)
	if dishName != "" {
		dishPageReq := test.NewJSONRequest("GET", "/admin/dish/page?name="+dishName+"&page=1&pageSize=10", nil, token)
		dishPageRec := httptest.NewRecorder()
		r.ServeHTTP(dishPageRec, dishPageReq)
		json.Unmarshal(dishPageRec.Body.Bytes(), &resp)
		var dp struct {
			Records []struct {
				ID     int64  `json:"id"`
				Name   string `json:"name"`
				Status int    `json:"status"`
			} `json:"records"`
		}
		json.Unmarshal(resp.Data, &dp)
		for _, d := range dp.Records {
			if d.Name == dishName {
				toggleReq := test.NewJSONRequest("PUT", "/admin/dish/status/"+itoa(d.ID), nil, token)
				toggleRec := httptest.NewRecorder()
				r.ServeHTTP(toggleRec, toggleReq)
				delReq := test.NewJSONRequest("DELETE", "/admin/dish?ids="+itoa(d.ID), nil, token)
				delRec := httptest.NewRecorder()
				r.ServeHTTP(delRec, delReq)
			}
		}
	}

	// 3. Delete category by name (toggle status off first if needed)
	if categoryName != "" {
		catPageReq := test.NewJSONRequest("GET", "/admin/category/page?name="+categoryName+"&page=1&pageSize=10", nil, token)
		catPageRec := httptest.NewRecorder()
		r.ServeHTTP(catPageRec, catPageReq)
		json.Unmarshal(catPageRec.Body.Bytes(), &resp)
		var cp struct {
			Records []struct {
				ID     int64  `json:"id"`
				Name   string `json:"name"`
				Status int    `json:"status"`
			} `json:"records"`
		}
		json.Unmarshal(resp.Data, &cp)
		for _, c := range cp.Records {
			if c.Name == categoryName {
				if c.Status == 1 {
					toggleReq := test.NewJSONRequest("PUT", "/admin/category/status/"+itoa(c.ID), nil, token)
					toggleRec := httptest.NewRecorder()
					r.ServeHTTP(toggleRec, toggleReq)
				}
				delReq := test.NewJSONRequest("DELETE", "/admin/category/"+itoa(c.ID), nil, token)
				delRec := httptest.NewRecorder()
				r.ServeHTTP(delRec, delReq)
			}
		}
	}
}

// cleanupTestDishAndCategory is a convenience wrapper for tests without setmeals.
func cleanupTestDishAndCategory(r http.Handler, token, dishName, categoryName string) {
	cleanupTestData(r, token, "", dishName, categoryName)
}

func TestEmployeeLogin(t *testing.T) {
	r := test.GetRouter()

	t.Run("login with correct credentials", func(t *testing.T) {
		body := map[string]string{"username": "admin", "password": "123456"}
		req := test.NewJSONRequest("POST", "/admin/employee/login", body, "")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		var resp apiResponse
		jsonDecode(rec, &resp)

		if resp.Code != 1 {
			t.Fatalf("expected code 1, got %d, message: %s", resp.Code, resp.Message)
		}

		var loginData struct {
			ID       int64  `json:"id"`
			Token    string `json:"token"`
			UserName string `json:"userName"`
		}
		json.Unmarshal(resp.Data, &loginData)
		if loginData.Token == "" {
			t.Fatal("token should not be empty")
		}
	})

	t.Run("login with wrong password", func(t *testing.T) {
		body := map[string]string{"username": "admin", "password": "wrongpassword"}
		req := test.NewJSONRequest("POST", "/admin/employee/login", body, "")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		var resp apiResponse
		jsonDecode(rec, &resp)
		if resp.Code == 1 {
			t.Fatal("expected error code for wrong password")
		}
	})
}

func TestEmployeePage(t *testing.T) {
	r := test.GetRouter()
	token := loginAdmin()

	req := test.NewJSONRequest("GET", "/admin/employee/page?page=1&pageSize=10", nil, token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	var resp apiResponse
	jsonDecode(rec, &resp)
	if resp.Code != 1 {
		t.Fatalf("expected code 1, got %d, message: %s", resp.Code, resp.Message)
	}

	var pageData struct {
		Total int64 `json:"total"`
	}
	json.Unmarshal(resp.Data, &pageData)
	if pageData.Total == 0 {
		t.Fatal("expected at least one employee")
	}
}

func TestEmployeeCRUD(t *testing.T) {
	r := test.GetRouter()
	token := loginAdmin()
	var employeeID int64

	t.Run("save new employee", func(t *testing.T) {
		body := map[string]interface{}{
			"username": "testuser_int",
			"name":     "集成测试用户",
			"phone":    "13800138000",
			"sex":      "男",
			"idNumber": "110101199001011234",
		}
		req := test.NewJSONRequest("POST", "/admin/employee", body, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		var resp apiResponse
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("save failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("find by name search", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/employee/page?name=集成测试用户&page=1&pageSize=5", nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		var resp apiResponse
		jsonDecode(rec, &resp)
		var pageData struct {
			Records []struct {
				ID       int64  `json:"id"`
				Username string `json:"username"`
			} `json:"records"`
		}
		json.Unmarshal(resp.Data, &pageData)

		for _, r := range pageData.Records {
			if r.Username == "testuser_int" {
				employeeID = r.ID
				break
			}
		}
		if employeeID == 0 {
			t.Fatal("testuser_int not found")
		}
	})

	t.Run("get by id", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/employee/"+itoa(employeeID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		var resp apiResponse
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("get failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("update employee", func(t *testing.T) {
		body := map[string]interface{}{
			"id":       employeeID,
			"username": "testuser_int",
			"name":     "集成测试用户已修改",
			"phone":    "13900139000",
			"sex":      "女",
			"idNumber": "110101199001011234",
		}
		req := test.NewJSONRequest("PUT", "/admin/employee", body, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		var resp apiResponse
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("update failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("delete employee", func(t *testing.T) {
		req := test.NewJSONRequest("DELETE", "/admin/employee/delete/"+itoa(employeeID), nil, token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		var resp apiResponse
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("delete failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})
}

func TestEmployeeStatusToggle(t *testing.T) {
	r := test.GetRouter()
	token := loginAdmin()

	// Create test employee
	body := map[string]interface{}{
		"username": "teststatus_int",
		"name":     "状态测试",
		"phone":    "13800138001",
		"sex":      "男",
		"idNumber": "110101199002021234",
	}
	req := test.NewJSONRequest("POST", "/admin/employee", body, token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	// Find ID
	var employeeID int64
	pageReq := test.NewJSONRequest("GET", "/admin/employee/page?name=状态测试&page=1&pageSize=5", nil, token)
	pageRec := httptest.NewRecorder()
	r.ServeHTTP(pageRec, pageReq)
	var resp apiResponse
	jsonDecode(pageRec, &resp)
	var pageData struct {
		Records []struct {
			ID     int64 `json:"id"`
			Status int   `json:"status"`
		} `json:"records"`
	}
	json.Unmarshal(resp.Data, &pageData)
	if len(pageData.Records) == 0 {
		t.Skip("test employee not found")
	}
	employeeID = pageData.Records[0].ID
	initialStatus := pageData.Records[0].Status

	// Toggle
	toggleReq := test.NewJSONRequest("PUT", "/admin/employee/status/"+itoa(employeeID), nil, token)
	toggleRec := httptest.NewRecorder()
	r.ServeHTTP(toggleRec, toggleReq)
	var toggleResp apiResponse
	jsonDecode(toggleRec, &toggleResp)
	if toggleResp.Code != 1 {
		t.Fatalf("toggle failed, code: %d, message: %s", toggleResp.Code, toggleResp.Message)
	}

	// Verify changed
	getReq := test.NewJSONRequest("GET", "/admin/employee/"+itoa(employeeID), nil, token)
	getRec := httptest.NewRecorder()
	r.ServeHTTP(getRec, getReq)
	var getResp apiResponse
	jsonDecode(getRec, &getResp)
	var empData struct {
		Status int `json:"status"`
	}
	json.Unmarshal(getResp.Data, &empData)
	if empData.Status == initialStatus {
		t.Fatal("status should have changed")
	}

	// Cleanup
	delReq := test.NewJSONRequest("DELETE", "/admin/employee/delete/"+itoa(employeeID), nil, token)
	delRec := httptest.NewRecorder()
	r.ServeHTTP(delRec, delReq)
}

func TestEmployeeCurrent(t *testing.T) {
	r := test.GetRouter()
	token := loginAdmin()

	req := test.NewJSONRequest("GET", "/admin/employee/current", nil, token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	var resp apiResponse
	jsonDecode(rec, &resp)
	if resp.Code != 1 {
		t.Fatalf("current failed, code: %d, message: %s", resp.Code, resp.Message)
	}

	var empData struct {
		Username string `json:"username"`
	}
	json.Unmarshal(resp.Data, &empData)
	if empData.Username != "admin" {
		t.Errorf("expected 'admin', got '%s'", empData.Username)
	}
}

func TestEmployeeLogout(t *testing.T) {
	r := test.GetRouter()

	// Fresh login
	body := map[string]string{"username": "admin", "password": "123456"}
	req := test.NewJSONRequest("POST", "/admin/employee/login", body, "")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	var loginResp apiResponse
	jsonDecode(rec, &loginResp)
	var loginData struct {
		Token string `json:"token"`
	}
	json.Unmarshal(loginResp.Data, &loginData)

	// Logout
	logoutReq := test.NewJSONRequest("POST", "/admin/employee/logout", nil, loginData.Token)
	logoutRec := httptest.NewRecorder()
	r.ServeHTTP(logoutRec, logoutReq)
	var resp apiResponse
	jsonDecode(logoutRec, &resp)
	if resp.Code != 1 {
		t.Fatalf("logout failed")
	}

	// Verify token expired
	pageReq := test.NewJSONRequest("GET", "/admin/employee/page", nil, loginData.Token)
	pageRec := httptest.NewRecorder()
	r.ServeHTTP(pageRec, pageReq)
	var pageResp apiResponse
	jsonDecode(pageRec, &pageResp)
	if pageResp.Code == 1 {
		t.Fatal("token should be invalid after logout")
	}
}
