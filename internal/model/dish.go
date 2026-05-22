package model

import "time"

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

func (Dish) TableName() string {
	return "dish"
}
