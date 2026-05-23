//go:build integration

package tests

import (
	"encoding/json"
	"net/http/httptest"
	"sky-takeout-go/internal/test"
	"testing"
)

func TestOrderFlow(t *testing.T) {
	r := test.GetRouter()
	adminToken := loginAdmin()

	// Clean up stale data from previous failed runs
	cleanupTestDishAndCategory(r, adminToken, "订单测试菜品", "订单测试菜品分类")

	// Setup: create dish category and dish as admin
	catBody := map[string]interface{}{"name": "订单测试菜品分类", "type": 1, "sort": 99}
	catReq := test.NewJSONRequest("POST", "/admin/category", catBody, adminToken)
	catRec := httptest.NewRecorder()
	r.ServeHTTP(catRec, catReq)

	var dishCategoryID int64
	catPageReq := test.NewJSONRequest("GET", "/admin/category/page?name=订单测试菜品分类&page=1&pageSize=5", nil, adminToken)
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
		dishCategoryID = cp.Records[0].ID
	}

	dishBody := map[string]interface{}{
		"name":       "订单测试菜品",
		"categoryId": dishCategoryID,
		"price":      25.0,
		"pic":        "http://example.com/orderdish.jpg",
		"detail":     "订单测试菜品描述",
		"status":     1,
	}
	dishReq := test.NewJSONRequest("POST", "/admin/dish", dishBody, adminToken)
	dishRec := httptest.NewRecorder()
	r.ServeHTTP(dishRec, dishReq)

	var dishID int64
	dishPageReq := test.NewJSONRequest("GET", "/admin/dish/page?name=订单测试菜品&page=1&pageSize=5", nil, adminToken)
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
		if r.Name == "订单测试菜品" {
			dishID = r.ID
			break
		}
	}
	if dishID == 0 {
		t.Fatal("dish not found for order test")
	}

	// Setup: login as user
	userLoginBody := map[string]string{"code": "ordertest_user"}
	userLoginReq := test.NewJSONRequest("POST", "/user/user/login", userLoginBody, "")
	userLoginRec := httptest.NewRecorder()
	r.ServeHTTP(userLoginRec, userLoginReq)
	var userResp struct {
		Code int `json:"code"`
		Data struct {
			Token string `json:"token"`
			ID    int64  `json:"id"`
		} `json:"data"`
	}
	json.Unmarshal(userLoginRec.Body.Bytes(), &userResp)
	if userResp.Code != 1 {
		t.Fatalf("user login failed")
	}
	userToken := userResp.Data.Token

	// Setup: create address for user
	addrBody := map[string]interface{}{
		"consignee":    "测试用户",
		"sex":          "男",
		"phone":        "13800000001",
		"provinceCode": "110000",
		"provinceName": "北京市",
		"cityCode":     "110100",
		"cityName":     "北京市",
		"districtCode": "110101",
		"districtName": "东城区",
		"detail":       "测试街道1号",
		"label":        "家",
		"isDefault":    1,
	}
	addrReq := test.NewJSONRequest("POST", "/user/addressBook", addrBody, userToken)
	addrRec := httptest.NewRecorder()
	r.ServeHTTP(addrRec, addrReq)
	jsonDecode(addrRec, &resp)
	if resp.Code != 1 {
		t.Fatalf("create address failed, code: %d, message: %s", resp.Code, resp.Message)
	}

	var addressBookID int64
	listReq := test.NewJSONRequest("GET", "/user/addressBook/list", nil, userToken)
	listRec := httptest.NewRecorder()
	r.ServeHTTP(listRec, listReq)
	jsonDecode(listRec, &resp)
	var addresses []struct {
		ID int64 `json:"id"`
	}
	json.Unmarshal(resp.Data, &addresses)
	if len(addresses) > 0 {
		addressBookID = addresses[0].ID
	}
	if addressBookID == 0 {
		t.Fatal("address not found")
	}

	var orderID int64

	t.Run("add to cart and submit order", func(t *testing.T) {
		cartBody := map[string]interface{}{
			"dishId":     dishID,
			"dishFlavor": "不辣",
		}
		cartReq := test.NewJSONRequest("POST", "/user/shoppingCart/add", cartBody, userToken)
		cartRec := httptest.NewRecorder()
		r.ServeHTTP(cartRec, cartReq)
		jsonDecode(cartRec, &resp)
		if resp.Code != 1 {
			t.Fatalf("add to cart failed, code: %d, message: %s", resp.Code, resp.Message)
		}

		orderBody := map[string]interface{}{
			"addressBookId":   addressBookID,
			"payMethod":       1,
			"remark":          "测试订单备注",
			"packAmount":      1.0,
			"tablewareNumber": 1,
			"tablewareStatus": 0,
			"deliveryStatus":  1,
		}
		orderReq := test.NewJSONRequest("POST", "/user/order/submit", orderBody, userToken)
		orderRec := httptest.NewRecorder()
		r.ServeHTTP(orderRec, orderReq)
		var submitResp struct {
			Code int `json:"code"`
			Data struct {
				ID int64 `json:"id"`
			} `json:"data"`
		}
		json.Unmarshal(orderRec.Body.Bytes(), &submitResp)
		if submitResp.Code != 1 {
			var errResp map[string]interface{}
			json.Unmarshal(orderRec.Body.Bytes(), &errResp)
			t.Fatalf("submit order failed, code: %d, message: %v", submitResp.Code, errResp["message"])
		}
		orderID = submitResp.Data.ID
		if orderID == 0 {
			t.Fatal("order ID is 0")
		}
	})

	t.Run("admin page query orders", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/order/conditionSearch?page=1&pageSize=10", nil, adminToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("admin page query failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("admin get order detail", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/order/details/"+itoa(orderID), nil, adminToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("admin get detail failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("user list orders", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/user/order/list?page=1&pageSize=10", nil, userToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("user list failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("user get order detail", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/user/order/orderDetail/"+itoa(orderID), nil, userToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("user get detail failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("payment", func(t *testing.T) {
		payBody := map[string]interface{}{
			"orderNumber": "", // Payment finds by number, but we can skip this
			"payMethod":   1,
		}
		// Get the order number first
		detailReq := test.NewJSONRequest("GET", "/admin/order/details/"+itoa(orderID), nil, adminToken)
		detailRec := httptest.NewRecorder()
		r.ServeHTTP(detailRec, detailReq)
		var detailResp struct {
			Code int `json:"code"`
			Data struct {
				Number string `json:"number"`
			} `json:"data"`
		}
		json.Unmarshal(detailRec.Body.Bytes(), &detailResp)

		payBody["orderNumber"] = detailResp.Data.Number
		payReq := test.NewJSONRequest("POST", "/user/order/payment", payBody, userToken)
		payRec := httptest.NewRecorder()
		r.ServeHTTP(payRec, payReq)
		jsonDecode(payRec, &resp)
		if resp.Code != 1 {
			t.Fatalf("payment failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("admin confirm order", func(t *testing.T) {
		confirmBody := map[string]interface{}{"id": orderID}
		req := test.NewJSONRequest("PUT", "/admin/order/confirm", confirmBody, adminToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("confirm failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("admin delivery order", func(t *testing.T) {
		req := test.NewJSONRequest("PUT", "/admin/order/delivery/"+itoa(orderID), nil, adminToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("delivery failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("admin complete order", func(t *testing.T) {
		req := test.NewJSONRequest("PUT", "/admin/order/complete/"+itoa(orderID), nil, adminToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("complete failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	t.Run("admin order statistics", func(t *testing.T) {
		req := test.NewJSONRequest("GET", "/admin/order/statistics", nil, adminToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("statistics failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	// Test user cancel: create a second order, then cancel it
	t.Run("user cancel order", func(t *testing.T) {
		// Add to cart again
		cartBody := map[string]interface{}{
			"dishId":     dishID,
			"dishFlavor": "微辣",
		}
		cartReq := test.NewJSONRequest("POST", "/user/shoppingCart/add", cartBody, userToken)
		cartRec := httptest.NewRecorder()
		r.ServeHTTP(cartRec, cartReq)
		jsonDecode(cartRec, &resp)
		if resp.Code != 1 {
			t.Fatalf("add to cart failed, code: %d, message: %s", resp.Code, resp.Message)
		}

		orderBody := map[string]interface{}{
			"addressBookId":   addressBookID,
			"payMethod":       1,
			"remark":          "取消测试订单",
			"packAmount":      1.0,
			"tablewareNumber": 1,
			"tablewareStatus": 0,
			"deliveryStatus":  1,
		}
		orderReq := test.NewJSONRequest("POST", "/user/order/submit", orderBody, userToken)
		orderRec := httptest.NewRecorder()
		r.ServeHTTP(orderRec, orderReq)
		var submitResp struct {
			Code int `json:"code"`
			Data struct {
				ID int64 `json:"id"`
			} `json:"data"`
		}
		json.Unmarshal(orderRec.Body.Bytes(), &submitResp)
		if submitResp.Code != 1 {
			t.Fatalf("submit second order failed")
		}
		cancelOrderID := submitResp.Data.ID

		cancelBody := map[string]interface{}{"id": cancelOrderID, "cancelReason": "用户测试取消"}
		cancelReq := test.NewJSONRequest("PUT", "/user/order/cancel", cancelBody, userToken)
		cancelRec := httptest.NewRecorder()
		r.ServeHTTP(cancelRec, cancelReq)
		jsonDecode(cancelRec, &resp)
		if resp.Code != 1 {
			t.Fatalf("cancel failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	// Test remind
	t.Run("user remind order", func(t *testing.T) {
		remindBody := map[string]interface{}{"id": orderID}
		req := test.NewJSONRequest("POST", "/user/order/remind", remindBody, userToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("remind failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	// Test again
	t.Run("user again order", func(t *testing.T) {
		againBody := map[string]interface{}{"id": orderID}
		req := test.NewJSONRequest("POST", "/user/order/again", againBody, userToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		jsonDecode(rec, &resp)
		if resp.Code != 1 {
			t.Fatalf("again failed, code: %d, message: %s", resp.Code, resp.Message)
		}
	})

	// Cleanup: toggle dish status off, then delete dish and category
	toggleReq := test.NewJSONRequest("PUT", "/admin/dish/status/"+itoa(dishID), nil, adminToken)
	toggleRec := httptest.NewRecorder()
	r.ServeHTTP(toggleRec, toggleReq)
	delDishReq := test.NewJSONRequest("DELETE", "/admin/dish?ids="+itoa(dishID), nil, adminToken)
	delDishRec := httptest.NewRecorder()
	r.ServeHTTP(delDishRec, delDishReq)
	delCatReq := test.NewJSONRequest("DELETE", "/admin/category/"+itoa(dishCategoryID), nil, adminToken)
	delCatRec := httptest.NewRecorder()
	r.ServeHTTP(delCatRec, delCatReq)
}
