// Package employee 实现员工领域：模型、数据访问、业务逻辑与 HTTP 接口。
package employee

import "time"

// Employee 员工模型，对应 employee 表。
type Employee struct {
	ID         int64     `gorm:"column:id" json:"id"`
	Name       string    `gorm:"column:name" json:"name"`
	Username   string    `gorm:"column:username" json:"username"`
	Password   string    `gorm:"column:password" json:"-"`
	Phone      string    `gorm:"column:phone" json:"phone"`
	Sex        string    `gorm:"column:sex" json:"sex"`
	IDNumber   string    `gorm:"column:id_number" json:"idNumber"`
	Status     int       `gorm:"column:status" json:"status"`
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
	UpdateTime time.Time `gorm:"column:update_time" json:"updateTime"`
	CreateUser int64     `gorm:"column:create_user" json:"createUser"`
	UpdateUser int64     `gorm:"column:update_user" json:"updateUser"`
}

// TableName 指定表名。
func (Employee) TableName() string { return "employee" }

// LoginRequest 登录请求。
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应。
type LoginResponse struct {
	ID       int64  `json:"id"`
	UserName string `json:"userName"`
	Name     string `json:"name"`
	Token    string `json:"token"`
}

// PageQuery 分页查询参数（来自 URL query）。
type PageQuery struct {
	Name     string `form:"name"`
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
}

// SaveRequest 新增员工请求。
type SaveRequest struct {
	Username string `json:"username" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Phone    string `json:"phone"`
	Sex      string `json:"sex"`
	IDNumber string `json:"idNumber"`
}

// UpdateRequest 修改员工请求。
type UpdateRequest struct {
	ID       int64  `json:"id" binding:"required"`
	Username string `json:"username" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Phone    string `json:"phone"`
	Sex      string `json:"sex"`
	IDNumber string `json:"idNumber"`
}

// PasswordRequest 修改密码请求，兼容前端两套字段命名。
type PasswordRequest struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
	OldPwd      string `json:"oldPwd"`
	NewPwd      string `json:"newPwd"`
}

func (r PasswordRequest) oldPassword() string {
	if r.OldPassword != "" {
		return r.OldPassword
	}
	return r.OldPwd
}

func (r PasswordRequest) newPassword() string {
	if r.NewPassword != "" {
		return r.NewPassword
	}
	return r.NewPwd
}
