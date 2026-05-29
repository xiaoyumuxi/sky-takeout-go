// Package user 实现用户端用户与地址簿领域。
package user

import "time"

// User 用户模型，对应 user 表。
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

// TableName 指定表名。
func (User) TableName() string { return "user" }

// AddressBook 地址簿模型，对应 address_book 表。
type AddressBook struct {
	ID           int64  `gorm:"column:id" json:"id"`
	UserID       int64  `gorm:"column:user_id" json:"userId"`
	Consignee    string `gorm:"column:consignee" json:"consignee"`
	Sex          string `gorm:"column:sex" json:"sex"`
	Phone        string `gorm:"column:phone" json:"phone"`
	ProvinceCode string `gorm:"column:province_code" json:"provinceCode"`
	ProvinceName string `gorm:"column:province_name" json:"provinceName"`
	CityCode     string `gorm:"column:city_code" json:"cityCode"`
	CityName     string `gorm:"column:city_name" json:"cityName"`
	DistrictCode string `gorm:"column:district_code" json:"districtCode"`
	DistrictName string `gorm:"column:district_name" json:"districtName"`
	Detail       string `gorm:"column:detail" json:"detail"`
	Label        string `gorm:"column:label" json:"label"`
	IsDefault    int    `gorm:"column:is_default" json:"isDefault"`
}

// TableName 指定表名。
func (AddressBook) TableName() string { return "address_book" }

// LoginRequest 用户登录请求（模拟微信登录）。
type LoginRequest struct {
	Code   string `json:"code"`
	OpenID string `json:"openid"`
	Phone  string `json:"phone"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
}

// LoginResponse 用户登录响应。
type LoginResponse struct {
	ID     int64  `json:"id"`
	OpenID string `json:"openid"`
	Token  string `json:"token"`
}

// AddressRequest 地址簿新增/修改请求。
type AddressRequest struct {
	ID           int64  `json:"id"`
	Consignee    string `json:"consignee"`
	Sex          string `json:"sex"`
	Phone        string `json:"phone"`
	ProvinceCode string `json:"provinceCode"`
	ProvinceName string `json:"provinceName"`
	CityCode     string `json:"cityCode"`
	CityName     string `json:"cityName"`
	DistrictCode string `json:"districtCode"`
	DistrictName string `json:"districtName"`
	Detail       string `json:"detail"`
	Label        string `json:"label"`
	IsDefault    int    `json:"isDefault"`
}
