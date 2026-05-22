package model

import "time"

type User struct {
	ID         int64     `gorm:"column:id" json:"id"`
	OpenID     string    `gorm:"column:openid" json:"openid"`
	Name       string    `gorm:"column:name" json:"name"`
	Phone      string    `gorm:"column:phone" json:"phone"`
	Sex        string    `gorm:"column:sex" json:"sex"`
	IDNumber   string    `gorm:"column:id_number" json:"idNumber"`
	Avatar     string    `gorm:"column:avatar" json:"avatar"`
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
}

func (User) TableName() string {
	return "user"
}
