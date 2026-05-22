package dto

type SetmealDishDTO struct {
	ID        int64       `json:"id"`
	SetmealID int64       `json:"setmealId"`
	DishID    interface{} `json:"dishId"`
	Name      string      `json:"name"`
	Price     interface{} `json:"price"`
	Copies    interface{} `json:"copies"`
}

type SetmealSaveDTO struct {
	Name          string           `json:"name"`
	CategoryID    interface{}      `json:"categoryId"`
	Price         interface{}      `json:"price"`
	Pic           string           `json:"pic"`
	Detail        string           `json:"detail"`
	Status        interface{}      `json:"status"`
	SetmealDishes []SetmealDishDTO `json:"setmealDishes"`
}

type SetmealUpdateDTO struct {
	ID            int64            `json:"id"`
	Name          string           `json:"name"`
	CategoryID    interface{}      `json:"categoryId"`
	Price         interface{}      `json:"price"`
	Pic           string           `json:"pic"`
	Detail        string           `json:"detail"`
	Status        interface{}      `json:"status"`
	SetmealDishes []SetmealDishDTO `json:"setmealDishes"`
}

type SetmealPageQueryDTO struct {
	Name       string `form:"name"`
	CategoryID string `form:"categoryId"`
	Status     string `form:"status"`
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
}
