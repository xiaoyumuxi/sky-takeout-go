// Package cart 实现购物车领域。
package cart

import (
	"time"

	"sky-takeout-go/internal/platform/web"
)

// Item 购物车项模型，对应 shopping_cart 表。
type Item struct {
	ID         int64     `gorm:"column:id" json:"id"`
	Name       string    `gorm:"column:name" json:"name"`
	Image      string    `gorm:"column:image" json:"image"`
	UserID     int64     `gorm:"column:user_id" json:"userId"`
	DishID     int64     `gorm:"column:dish_id" json:"dishId"`
	SetmealID  int64     `gorm:"column:setmeal_id" json:"setmealId"`
	DishFlavor string    `gorm:"column:dish_flavor" json:"dishFlavor"`
	Number     int       `gorm:"column:number" json:"number"`
	Amount     float64   `gorm:"column:amount" json:"amount"`
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
}

// TableName 指定表名。
func (Item) TableName() string { return "shopping_cart" }

// Request 购物车请求。DishID/SetmealID/Number 兼容字符串或数字。
type Request struct {
	ID         int64         `json:"id"`
	DishID     web.FlexInt64 `json:"dishId"`
	SetmealID  web.FlexInt64 `json:"setmealId"`
	DishFlavor string        `json:"dishFlavor"`
	Number     web.FlexInt   `json:"number"`
}
