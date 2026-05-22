package model

import "time"

type ShoppingCart struct {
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

func (ShoppingCart) TableName() string {
	return "shopping_cart"
}
