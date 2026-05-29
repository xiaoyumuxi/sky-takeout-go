package web

// 错误码规则：
//   成功/通用失败 0/1
//   通用     1xxx
//   员工     2xxx
//   分类     3xxx
//   菜品     4xxx
//   套餐     5xxx
//   订单     6xxx
//   用户     7xxx

const (
	CodeSuccess = 1 // 业务成功
	CodeFail    = 0 // 业务失败（无具体错误码，兼容原版前端）
)

// ==================== 通用 (1xxx) ====================

const (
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

// ==================== 通用哨兵错误 ====================

var (
	ErrInvalidParams = NewError(CodeInvalidParams, "参数错误")
	ErrUnauthorized  = NewError(CodeUnauthorized, "未登录")
	ErrTokenExpired  = NewError(CodeTokenExpired, "登录状态已失效，请重新登录")
	ErrForbidden     = NewError(CodeForbidden, "无权限")
	ErrNotFound      = NewError(CodeNotFound, "资源不存在")
	ErrDuplicate     = NewError(CodeDuplicate, "数据重复")
	ErrInternal      = NewError(CodeInternal, "系统繁忙")
	ErrDataError     = NewError(CodeDataError, "数据异常")
)
