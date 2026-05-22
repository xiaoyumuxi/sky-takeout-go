package vo

import "time"

type DishFlavorVO struct {
	ID     int64  `json:"id"`
	DishID int64  `json:"dishId"`
	Name   string `json:"name"`
	List   string `json:"list"`
}

type DishVO struct {
	ID         int64          `json:"id"`
	Name       string         `json:"name"`
	CategoryID int64          `json:"categoryId"`
	Price      float64        `json:"price"`
	Pic        string         `json:"pic"`
	Detail     string         `json:"detail"`
	Status     int            `json:"status"`
	UpdateTime time.Time      `json:"updateTime"`
	Flavors    []DishFlavorVO `json:"flavors,omitempty"`
}
