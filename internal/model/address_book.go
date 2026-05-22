package model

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

func (AddressBook) TableName() string {
	return "address_book"
}
