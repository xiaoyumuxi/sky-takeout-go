package model

import "time"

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

func (Setmeal) TableName() string {
	return "setmeal"
}
