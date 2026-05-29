// Package setmeal 实现套餐领域（含套餐菜品关系）。
package setmeal

import (
	"time"

	"sky-takeout-go/internal/platform/web"
)

// Setmeal 套餐模型，对应 setmeal 表。
type Setmeal struct {
	ID         int64     `gorm:"column:id" json:"id"`
	CategoryID int64     `gorm:"column:category_id" json:"categoryId"`
	Name       string    `gorm:"column:name" json:"name"`
	Price      float64   `gorm:"column:price" json:"price"`
	Status     int       `gorm:"column:status" json:"status"`
	Detail     string    `gorm:"column:description" json:"detail"`
	Pic        string    `gorm:"column:image" json:"pic"`
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
	UpdateTime time.Time `gorm:"column:update_time" json:"updateTime"`
	CreateUser int64     `gorm:"column:create_user" json:"createUser"`
	UpdateUser int64     `gorm:"column:update_user" json:"updateUser"`
}

// TableName 指定表名。
func (Setmeal) TableName() string { return "setmeal" }

// Dish 套餐菜品关系模型，对应 setmeal_dish 表。
type Dish struct {
	ID        int64   `gorm:"column:id" json:"id"`
	SetmealID int64   `gorm:"column:setmeal_id" json:"setmealId"`
	DishID    int64   `gorm:"column:dish_id" json:"dishId"`
	Name      string  `gorm:"column:name" json:"name"`
	Price     float64 `gorm:"column:price" json:"price"`
	Copies    int     `gorm:"column:copies" json:"copies"`
}

// TableName 指定表名。
func (Dish) TableName() string { return "setmeal_dish" }

// DishView 套餐菜品视图。
type DishView struct {
	ID        int64   `json:"id"`
	SetmealID int64   `json:"setmealId"`
	DishID    int64   `json:"dishId"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Copies    int     `json:"copies"`
}

// View 套餐视图。
type View struct {
	ID            int64      `json:"id"`
	CategoryID    int64      `json:"categoryId"`
	Name          string     `json:"name"`
	Price         float64    `json:"price"`
	Status        int        `json:"status"`
	Detail        string     `json:"detail"`
	Pic           string     `json:"pic"`
	UpdateTime    time.Time  `json:"updateTime"`
	SetmealDishes []DishView `json:"setmealDishes,omitempty"`
}

// DishRequest 套餐菜品请求。DishID/Price/Copies 兼容字符串或数字。
type DishRequest struct {
	ID        int64         `json:"id"`
	SetmealID int64         `json:"setmealId"`
	DishID    web.FlexInt64 `json:"dishId"`
	Name      string        `json:"name"`
	Price     web.FlexFloat `json:"price"`
	Copies    web.FlexInt   `json:"copies"`
}

// SaveRequest 新增套餐请求。
type SaveRequest struct {
	Name          string        `json:"name"`
	CategoryID    web.FlexInt64 `json:"categoryId"`
	Price         web.FlexFloat `json:"price"`
	Pic           string        `json:"pic"`
	Detail        string        `json:"detail"`
	Status        web.FlexInt   `json:"status"`
	SetmealDishes []DishRequest `json:"setmealDishes"`
}

// UpdateRequest 修改套餐请求。
type UpdateRequest struct {
	ID            int64         `json:"id"`
	Name          string        `json:"name"`
	CategoryID    web.FlexInt64 `json:"categoryId"`
	Price         web.FlexFloat `json:"price"`
	Pic           string        `json:"pic"`
	Detail        string        `json:"detail"`
	Status        web.FlexInt   `json:"status"`
	SetmealDishes []DishRequest `json:"setmealDishes"`
}

// PageQuery 分页查询参数。
type PageQuery struct {
	Name       string `form:"name"`
	CategoryID string `form:"categoryId"`
	Status     string `form:"status"`
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
}

func toView(s Setmeal, dishes []Dish) View {
	return View{
		ID:            s.ID,
		CategoryID:    s.CategoryID,
		Name:          s.Name,
		Price:         s.Price,
		Status:        s.Status,
		Detail:        s.Detail,
		Pic:           s.Pic,
		UpdateTime:    s.UpdateTime,
		SetmealDishes: toDishViews(dishes),
	}
}

func toViews(setmeals []Setmeal, dishMap map[int64][]Dish) []View {
	views := make([]View, 0, len(setmeals))
	for _, s := range setmeals {
		views = append(views, toView(s, dishMap[s.ID]))
	}
	return views
}

func toDishViews(dishes []Dish) []DishView {
	views := make([]DishView, 0, len(dishes))
	for _, d := range dishes {
		views = append(views, DishView{
			ID:        d.ID,
			SetmealID: d.SetmealID,
			DishID:    d.DishID,
			Name:      d.Name,
			Price:     d.Price,
			Copies:    d.Copies,
		})
	}
	return views
}
