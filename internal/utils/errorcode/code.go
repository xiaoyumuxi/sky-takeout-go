package errorcode

import (
	"errors"
	"fmt"
)

// 错误码规则：
//   通用     1xxx
//   员工     2xxx
//   分类     3xxx
//   菜品     4xxx
//   套餐     5xxx
//   订单     6xxx
//   用户     7xxx

// ==================== 通用 (1xxx) ====================

const (
	CodeSuccess       = 1
	CodeUnknown       = 1000
	CodeInvalidParams = 1001
	CodeUnauthorized  = 1002
	CodeTokenExpired  = 1003
	CodeForbidden     = 1004
	CodeNotFound      = 1005
	CodeDuplicate     = 1006
	CodeInternal      = 1007
	CodeDataError     = 1008
)

// ==================== 员工 (2xxx) ====================

const (
	CodeEmployeeNotFound    = 2001
	CodeEmployeeDisabled    = 2002
	CodeEmployeePwdWrong    = 2003
	CodeEmployeeExist       = 2004
	CodeEmployeeSelfOp      = 2005
	CodeEmployeePwdSame     = 2006
	CodeEmployeeOldPwdWrong = 2007
)

// ==================== 分类 (3xxx) ====================

const (
	CodeCategoryNotFound      = 3001
	CodeCategoryInUse         = 3002
	CodeCategoryNameDuplicate = 3003
	CodeCategoryHasDish       = 3004
	CodeCategoryHasSetmeal    = 3005
)

// ==================== 菜品 (4xxx) ====================

const (
	CodeDishNotFound     = 4001
	CodeDishInSetmeal    = 4002
	CodeDishCategoryMiss = 4003
	CodeDishFlavorError  = 4004
)

// ==================== 套餐 (5xxx) ====================

const (
	CodeSetmealNotFound     = 5001
	CodeSetmealDishMiss     = 5002
	CodeSetmealCategoryMiss = 5003
)

// ==================== 订单 (6xxx) ====================

const (
	CodeOrderNotFound     = 6001
	CodeCartEmpty         = 6002
	CodeOrderStatusErr    = 6003
	CodeOrderNoPermission = 6004
	CodeAddressInvalid    = 6005
	CodeOrderPayFailed    = 6006
)

// ==================== 用户 (7xxx) ====================

const (
	CodeUserNotFound = 7001
	CodeUserLoginErr = 7002
)

// BizError 业务错误，携带错误码
type BizError struct {
	Code int
	Msg  string
}

func (e *BizError) Error() string {
	return e.Msg
}

func (e *BizError) Unwrap() error {
	return errors.New(e.Msg)
}

// New 创建一个业务错误
func New(code int, msg string) *BizError {
	return &BizError{Code: code, Msg: msg}
}

// Newf 格式化创建业务错误
func Newf(code int, format string, args ...any) *BizError {
	return &BizError{Code: code, Msg: fmt.Sprintf(format, args...)}
}

// ==================== 通用哨兵错误 ====================

var (
	ErrInvalidParams = New(CodeInvalidParams, "参数错误")
	ErrUnauthorized  = New(CodeUnauthorized, "未登录")
	ErrTokenExpired  = New(CodeTokenExpired, "登录状态已失效，请重新登录")
	ErrForbidden     = New(CodeForbidden, "无权限")
	ErrNotFound      = New(CodeNotFound, "资源不存在")
	ErrDuplicate     = New(CodeDuplicate, "数据重复")
	ErrInternal      = New(CodeInternal, "系统繁忙")
	ErrDataError     = New(CodeDataError, "数据异常")
)

// ==================== 员工模块哨兵错误 ====================

var (
	ErrEmployeeNotFound    = New(CodeEmployeeNotFound, "员工不存在")
	ErrEmployeeDisabled    = New(CodeEmployeeDisabled, "当前账号已禁用")
	ErrEmployeePwdWrong    = New(CodeEmployeePwdWrong, "密码错误")
	ErrEmployeeExist       = New(CodeEmployeeExist, "用户名已存在")
	ErrEmployeeSelfOp      = New(CodeEmployeeSelfOp, "不允许操作自己的账号")
	ErrEmployeeOldPwdWrong = New(CodeEmployeeOldPwdWrong, "原密码错误")
)

// ==================== 分类模块哨兵错误 ====================

var (
	ErrCategoryNotFound      = New(CodeCategoryNotFound, "分类不存在")
	ErrCategoryHasDish       = New(CodeCategoryHasDish, "分类关联了菜品，无法删除")
	ErrCategoryHasSetmeal    = New(CodeCategoryHasSetmeal, "分类关联了套餐，无法删除")
	ErrCategoryNameDuplicate = New(CodeCategoryNameDuplicate, "分类名称已存在")
)

// ==================== 菜品模块哨兵错误 ====================

var (
	ErrDishNotFound     = New(CodeDishNotFound, "菜品不存在")
	ErrDishInSetmeal    = New(CodeDishInSetmeal, "菜品关联了套餐，无法删除")
	ErrDishCategoryMiss = New(CodeDishCategoryMiss, "菜品分类不存在")
)

// ==================== 套餐模块哨兵错误 ====================

var (
	ErrSetmealNotFound = New(CodeSetmealNotFound, "套餐不存在")
)

// ==================== 订单模块哨兵错误 ====================

var (
	ErrOrderNotFound     = New(CodeOrderNotFound, "订单不存在")
	ErrCartEmpty         = New(CodeCartEmpty, "购物车为空")
	ErrOrderStatusErr    = New(CodeOrderStatusErr, "当前订单状态不允许操作")
	ErrOrderNoPermission = New(CodeOrderNoPermission, "无权操作此订单")
	ErrAddressInvalid    = New(CodeAddressInvalid, "地址信息有误")
)

// ==================== 用户模块哨兵错误 ====================

var (
	ErrUserNotFound = New(CodeUserNotFound, "用户不存在")
)

// HasCode 判断 error 是否包含指定错误码（支持 errors.As 链式查找）
func HasCode(err error, code int) bool {
	var e *BizError
	if errors.As(err, &e) {
		return e.Code == code
	}
	return false
}
