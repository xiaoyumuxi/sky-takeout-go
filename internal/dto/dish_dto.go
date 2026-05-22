package dto

type DishFlavorDTO struct {
	ID     int64  `json:"id"`
	DishID int64  `json:"dishId"`
	Name   string `json:"name"`
	List   string `json:"list"`
}

type DishSaveDTO struct {
	Name       string          `json:"name"`
	CategoryID interface{}     `json:"categoryId"`
	Price      interface{}     `json:"price"`
	Pic        string          `json:"pic"`
	Detail     string          `json:"detail"`
	Status     interface{}     `json:"status"`
	Flavors    []DishFlavorDTO `json:"flavors"`
}

type DishUpdateDTO struct {
	ID         int64           `json:"id"`
	Name       string          `json:"name"`
	CategoryID interface{}     `json:"categoryId"`
	Price      interface{}     `json:"price"`
	Pic        string          `json:"pic"`
	Detail     string          `json:"detail"`
	Status     interface{}     `json:"status"`
	Flavors    []DishFlavorDTO `json:"flavors"`
}

type DishPageQueryDTO struct {
	Name       string `form:"name"`
	CategoryID string `form:"categoryId"`
	Status     string `form:"status"`
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
}
