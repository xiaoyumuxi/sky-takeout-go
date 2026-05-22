package model

type DishFlavor struct {
	ID     int64  `gorm:"column:id" json:"id"`
	DishID int64  `gorm:"column:dish_id" json:"dishId"`
	Name   string `gorm:"column:name" json:"name"`
	List   string `gorm:"column:value" json:"list"`
}

func (DishFlavor) TableName() string {
	return "dish_flavor"
}
