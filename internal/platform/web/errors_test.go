package web

import (
	"errors"
	"testing"
)

func TestError(t *testing.T) {
	err := NewError(CodeEmployeeNotFound, "员工不存在")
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

func TestErrorf(t *testing.T) {
	err := Errorf(CodeCategoryNotFound, "分类%d不存在", 42)
	if err.Code != CodeCategoryNotFound {
		t.Errorf("expected code %d", CodeCategoryNotFound)
	}
	if err.Msg != "分类42不存在" {
		t.Errorf("expected '分类42不存在', got '%s'", err.Msg)
	}
}

func TestHasCode(t *testing.T) {
	err := NewError(CodeDuplicate, "数据重复")
	if !HasCode(err, CodeDuplicate) {
		t.Error("HasCode should match the correct code")
	}
	if HasCode(err, CodeForbidden) {
		t.Error("HasCode should not match a different code")
	}
}

func TestHasCodePlainError(t *testing.T) {
	inner := NewError(CodeUnauthorized, "未登录")
	outer := errors.New("wrap: " + inner.Error())
	if HasCode(outer, CodeUnauthorized) {
		t.Error("HasCode should not match a plain error")
	}
}

func TestSentinelErrors(t *testing.T) {
	tests := []struct {
		err  *Error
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
	err := NewError(CodeForbidden, "无权限")
	var e *Error
	if !errors.As(err, &e) {
		t.Fatal("errors.As should find *Error")
	}
	if e.Code != CodeForbidden {
		t.Errorf("expected code %d", CodeForbidden)
	}
}
