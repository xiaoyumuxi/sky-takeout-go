package model

type OrderDetail struct {
	ID         int64   `gorm:"column:id" json:"id"`
	Name       string  `gorm:"column:name" json:"name"`
	Image      string  `gorm:"column:image" json:"image"`
	OrderID    int64   `gorm:"column:order_id" json:"orderId"`
	DishID     int64   `gorm:"column:dish_id" json:"dishId"`
	SetmealID  int64   `gorm:"column:setmeal_id" json:"setmealId"`
	DishFlavor string  `gorm:"column:dish_flavor" json:"dishFlavor"`
	Number     int     `gorm:"column:number" json:"number"`
	Amount     float64 `gorm:"column:amount" json:"amount"`
}

func (OrderDetail) TableName() string {
	return "order_detail"
}
