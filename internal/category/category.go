// Package category 实现分类领域。
package category

import (
	"time"

	"sky-takeout-go/internal/platform/web"
)

// Category 分类模型，对应 category 表。
type Category struct {
	ID         int64     `gorm:"column:id" json:"id"`
	Type       int       `gorm:"column:type" json:"type"`
	Name       string    `gorm:"column:name" json:"name"`
	Sort       int       `gorm:"column:sort" json:"sort"`
	Status     int       `gorm:"column:status" json:"status"`
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
	UpdateTime time.Time `gorm:"column:update_time" json:"updateTime"`
	CreateUser int64     `gorm:"column:create_user" json:"createUser"`
	UpdateUser int64     `gorm:"column:update_user" json:"updateUser"`
}

// TableName 指定表名。
func (Category) TableName() string { return "category" }

// View 返回给前端的分类视图。
type View struct {
	ID         int64     `json:"id"`
	Type       int       `json:"type"`
	Name       string    `json:"name"`
	Sort       int       `json:"sort"`
	Status     int       `json:"status"`
	CreateTime time.Time `json:"createTime"`
	UpdateTime time.Time `json:"updateTime"`
}

func toView(c Category) View {
	return View{
		ID:         c.ID,
		Type:       c.Type,
		Name:       c.Name,
		Sort:       c.Sort,
		Status:     c.Status,
		CreateTime: c.CreateTime,
		UpdateTime: c.UpdateTime,
	}
}

func toViews(categories []Category) []View {
	views := make([]View, 0, len(categories))
	for _, c := range categories {
		views = append(views, toView(c))
	}
	return views
}

// PageQuery 分页查询参数。
type PageQuery struct {
	Name     string `form:"name"`
	Type     string `form:"type"`
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
}

// SaveRequest 新增分类请求。Type/Sort 兼容字符串或数字。
type SaveRequest struct {
	Name string      `json:"name"`
	Type web.FlexInt `json:"type"`
	Sort web.FlexInt `json:"sort"`
}

// UpdateRequest 修改分类请求。
type UpdateRequest struct {
	ID   int64       `json:"id"`
	Name string      `json:"name"`
	Type web.FlexInt `json:"type"`
	Sort web.FlexInt `json:"sort"`
}
