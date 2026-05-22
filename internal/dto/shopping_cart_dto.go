package dto

type ShoppingCartDTO struct {
	ID         int64       `json:"id"`
	DishID     interface{} `json:"dishId"`
	SetmealID  interface{} `json:"setmealId"`
	DishFlavor string      `json:"dishFlavor"`
	Number     interface{} `json:"number"`
}
