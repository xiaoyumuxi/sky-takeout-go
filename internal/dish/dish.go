// Package dish 实现菜品领域（含菜品口味）。
package dish

import (
	"time"

	"sky-takeout-go/internal/platform/web"
)

// Dish 菜品模型，对应 dish 表。
type Dish struct {
	ID         int64     `gorm:"column:id" json:"id"`
	Name       string    `gorm:"column:name" json:"name"`
	CategoryID int64     `gorm:"column:category_id" json:"categoryId"`
	Price      float64   `gorm:"column:price" json:"price"`
	Pic        string    `gorm:"column:image" json:"pic"`
	Detail     string    `gorm:"column:description" json:"detail"`
	Status     int       `gorm:"column:status" json:"status"`
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
	UpdateTime time.Time `gorm:"column:update_time" json:"updateTime"`
	CreateUser int64     `gorm:"column:create_user" json:"createUser"`
	UpdateUser int64     `gorm:"column:update_user" json:"updateUser"`
}

// TableName 指定表名。
func (Dish) TableName() string { return "dish" }

// Flavor 菜品口味模型，对应 dish_flavor 表。
type Flavor struct {
	ID     int64  `gorm:"column:id" json:"id"`
	DishID int64  `gorm:"column:dish_id" json:"dishId"`
	Name   string `gorm:"column:name" json:"name"`
	List   string `gorm:"column:value" json:"list"`
}

// TableName 指定表名。
func (Flavor) TableName() string { return "dish_flavor" }

// FlavorView 口味视图。
type FlavorView struct {
	ID     int64  `json:"id"`
	DishID int64  `json:"dishId"`
	Name   string `json:"name"`
	List   string `json:"list"`
}

// View 菜品视图。
type View struct {
	ID         int64        `json:"id"`
	Name       string       `json:"name"`
	CategoryID int64        `json:"categoryId"`
	Price      float64      `json:"price"`
	Pic        string       `json:"pic"`
	Detail     string       `json:"detail"`
	Status     int          `json:"status"`
	UpdateTime time.Time    `json:"updateTime"`
	Flavors    []FlavorView `json:"flavors,omitempty"`
}

// FlavorRequest 口味请求。
type FlavorRequest struct {
	ID     int64  `json:"id"`
	DishID int64  `json:"dishId"`
	Name   string `json:"name"`
	List   string `json:"list"`
}

// SaveRequest 新增菜品请求。CategoryID/Price/Status 兼容字符串或数字。
type SaveRequest struct {
	Name       string          `json:"name"`
	CategoryID web.FlexInt64   `json:"categoryId"`
	Price      web.FlexFloat   `json:"price"`
	Pic        string          `json:"pic"`
	Detail     string          `json:"detail"`
	Status     web.FlexInt     `json:"status"`
	Flavors    []FlavorRequest `json:"flavors"`
}

// UpdateRequest 修改菜品请求。
type UpdateRequest struct {
	ID         int64           `json:"id"`
	Name       string          `json:"name"`
	CategoryID web.FlexInt64   `json:"categoryId"`
	Price      web.FlexFloat   `json:"price"`
	Pic        string          `json:"pic"`
	Detail     string          `json:"detail"`
	Status     web.FlexInt     `json:"status"`
	Flavors    []FlavorRequest `json:"flavors"`
}

// PageQuery 分页查询参数。
type PageQuery struct {
	Name       string `form:"name"`
	CategoryID string `form:"categoryId"`
	Status     string `form:"status"`
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
}

func toView(d Dish, flavors []Flavor) View {
	return View{
		ID:         d.ID,
		Name:       d.Name,
		CategoryID: d.CategoryID,
		Price:      d.Price,
		Pic:        d.Pic,
		Detail:     d.Detail,
		Status:     d.Status,
		UpdateTime: d.UpdateTime,
		Flavors:    toFlavorViews(flavors),
	}
}

func toViews(dishes []Dish, flavorMap map[int64][]Flavor) []View {
	views := make([]View, 0, len(dishes))
	for _, d := range dishes {
		views = append(views, toView(d, flavorMap[d.ID]))
	}
	return views
}

func toFlavorViews(flavors []Flavor) []FlavorView {
	views := make([]FlavorView, 0, len(flavors))
	for _, f := range flavors {
		views = append(views, FlavorView{ID: f.ID, DishID: f.DishID, Name: f.Name, List: f.List})
	}
	return views
}
