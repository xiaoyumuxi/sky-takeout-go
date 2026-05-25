package dto

type UserLoginDTO struct {
	Code   string `json:"code"`
	OpenID string `json:"openid"`
	Phone  string `json:"phone"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
}

type AddressBookDTO struct {
	ID           int64       `json:"id"`
	Consignee    string      `json:"consignee"`
	Sex          string      `json:"sex"`
	Phone        string      `json:"phone"`
	ProvinceCode string      `json:"provinceCode"`
	ProvinceName string      `json:"provinceName"`
	CityCode     string      `json:"cityCode"`
	CityName     string      `json:"cityName"`
	DistrictCode string      `json:"districtCode"`
	DistrictName string      `json:"districtName"`
	Detail       string      `json:"detail"`
	Label        interface{} `json:"label"`
	IsDefault    int         `json:"isDefault"`
}
