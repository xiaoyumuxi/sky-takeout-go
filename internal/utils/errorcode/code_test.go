package errorcode

import (
	"errors"
	"testing"
)

func TestBizError(t *testing.T) {
	err := New(CodeEmployeeNotFound, "员工不存在")
	if err.Code != CodeEmployeeNotFound {
		t.Errorf("expected code %d, got %d", CodeEmployeeNotFound, err.Code)
	}
	if err.Msg != "员工不存在" {
		t.Errorf("expected msg '员工不存在', got '%s'", err.Msg)
	}
	if err.Error() != "员工不存在" {
		t.Errorf("expected Error() '员工不存在', got '%s'", err.Error())
	}
}

func TestBizErrorUnwrap(t *testing.T) {
	err := New(CodeInvalidParams, "参数错误")
	unwrapped := errors.Unwrap(err)
	if unwrapped == nil || unwrapped.Error() != "参数错误" {
		t.Errorf("unwrapped message mismatch")
	}
}

func TestNewf(t *testing.T) {
	err := Newf(CodeCategoryNotFound, "分类%d不存在", 42)
	if err.Code != CodeCategoryNotFound {
		t.Errorf("expected code %d", CodeCategoryNotFound)
	}
	if err.Msg != "分类42不存在" {
		t.Errorf("expected '分类42不存在', got '%s'", err.Msg)
	}
}

func TestHasCode(t *testing.T) {
	err := New(CodeDuplicate, "数据重复")
	if !HasCode(err, CodeDuplicate) {
		t.Error("HasCode should match the correct code")
	}
	if HasCode(err, CodeForbidden) {
		t.Error("HasCode should not match a different code")
	}
}

func TestHasCodeWrapped(t *testing.T) {
	inner := New(CodeUnauthorized, "未登录")
	outer := errors.New("wrap: " + inner.Error())

	if HasCode(outer, CodeUnauthorized) {
		t.Error("HasCode should not unwrap a plain error")
	}
}

func TestHasCodeBizErrorWrapped(t *testing.T) {
	inner := New(CodeCategoryHasDish, "分类关联了菜品，无法删除")
	outer := Newf(CodeInternal, "内部错误: %v", inner)

	if !HasCode(outer, CodeInternal) {
		t.Error("HasCode should find the outer BizError code")
	}
	if HasCode(outer, CodeCategoryHasDish) {
		t.Error("HasCode should not find inner BizError code through BizError wrap")
	}
}

func TestSentinelErrors(t *testing.T) {
	tests := []struct {
		err  *BizError
		code int
		msg  string
	}{
		{ErrInvalidParams, CodeInvalidParams, "参数错误"},
		{ErrUnauthorized, CodeUnauthorized, "未登录"},
		{ErrTokenExpired, CodeTokenExpired, "登录状态已失效，请重新登录"},
		{ErrForbidden, CodeForbidden, "无权限"},
		{ErrNotFound, CodeNotFound, "资源不存在"},
		{ErrDuplicate, CodeDuplicate, "数据重复"},
		{ErrInternal, CodeInternal, "系统繁忙"},
		{ErrDataError, CodeDataError, "数据异常"},
		{ErrEmployeeNotFound, CodeEmployeeNotFound, "员工不存在"},
		{ErrEmployeeDisabled, CodeEmployeeDisabled, "当前账号已禁用"},
		{ErrEmployeePwdWrong, CodeEmployeePwdWrong, "密码错误"},
		{ErrEmployeeExist, CodeEmployeeExist, "用户名已存在"},
		{ErrEmployeeSelfOp, CodeEmployeeSelfOp, "不允许操作自己的账号"},
		{ErrEmployeeOldPwdWrong, CodeEmployeeOldPwdWrong, "原密码错误"},
		{ErrCategoryNotFound, CodeCategoryNotFound, "分类不存在"},
		{ErrCategoryHasDish, CodeCategoryHasDish, "分类关联了菜品，无法删除"},
		{ErrCategoryHasSetmeal, CodeCategoryHasSetmeal, "分类关联了套餐，无法删除"},
		{ErrCategoryNameDuplicate, CodeCategoryNameDuplicate, "分类名称已存在"},
		{ErrDishNotFound, CodeDishNotFound, "菜品不存在"},
		{ErrDishInSetmeal, CodeDishInSetmeal, "菜品关联了套餐，无法删除"},
		{ErrDishCategoryMiss, CodeDishCategoryMiss, "菜品分类不存在"},
		{ErrSetmealNotFound, CodeSetmealNotFound, "套餐不存在"},
		{ErrOrderNotFound, CodeOrderNotFound, "订单不存在"},
		{ErrCartEmpty, CodeCartEmpty, "购物车为空"},
		{ErrOrderStatusErr, CodeOrderStatusErr, "当前订单状态不允许操作"},
		{ErrOrderNoPermission, CodeOrderNoPermission, "无权操作此订单"},
		{ErrAddressInvalid, CodeAddressInvalid, "地址信息有误"},
		{ErrUserNotFound, CodeUserNotFound, "用户不存在"},
	}

	for _, tt := range tests {
		t.Run(tt.msg, func(t *testing.T) {
			if tt.err.Code != tt.code {
				t.Errorf("expected code %d, got %d", tt.code, tt.err.Code)
			}
			if tt.err.Msg != tt.msg {
				t.Errorf("expected msg '%s', got '%s'", tt.msg, tt.err.Msg)
			}
		})
	}
}

func TestErrorsAs(t *testing.T) {
	err := New(CodeForbidden, "无权限")

	var e *BizError
	if !errors.As(err, &e) {
		t.Fatal("errors.As should find BizError")
	}
	if e.Code != CodeForbidden {
		t.Errorf("expected code %d", CodeForbidden)
	}
}
