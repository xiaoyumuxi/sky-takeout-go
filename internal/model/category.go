package model

import "time"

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

func (Category) TableName() string {
	return "category"
}
