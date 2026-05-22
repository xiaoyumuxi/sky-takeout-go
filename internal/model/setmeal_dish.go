package model

type SetmealDish struct {
	ID        int64   `gorm:"column:id" json:"id"`
	SetmealID int64   `gorm:"column:setmeal_id" json:"setmealId"`
	DishID    int64   `gorm:"column:dish_id" json:"dishId"`
	Name      string  `gorm:"column:name" json:"name"`
	Price     float64 `gorm:"column:price" json:"price"`
	Copies    int     `gorm:"column:copies" json:"copies"`
}

func (SetmealDish) TableName() string {
	return "setmeal_dish"
}
