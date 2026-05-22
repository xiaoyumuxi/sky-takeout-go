package vo

import "time"

type SetmealDishVO struct {
	ID        int64   `json:"id"`
	SetmealID int64   `json:"setmealId"`
	DishID    int64   `json:"dishId"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Copies    int     `json:"copies"`
}

type SetmealVO struct {
	ID            int64           `json:"id"`
	CategoryID    int64           `json:"categoryId"`
	Name          string          `json:"name"`
	Price         float64         `json:"price"`
	Status        int             `json:"status"`
	Detail        string          `json:"detail"`
	Pic           string          `json:"pic"`
	UpdateTime    time.Time       `json:"updateTime"`
	SetmealDishes []SetmealDishVO `json:"setmealDishes,omitempty"`
}
