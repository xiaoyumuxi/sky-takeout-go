package dto

type CategoryPageQueryDTO struct {
	Name     string `form:"name"`
	Type     string `form:"type"`
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
}

type CategorySaveDTO struct {
	Name string      `json:"name"`
	Type interface{} `json:"type"`
	Sort interface{} `json:"sort"`
}

type CategoryUpdateDTO struct {
	ID   int64       `json:"id"`
	Name string      `json:"name"`
	Type interface{} `json:"type"`
	Sort interface{} `json:"sort"`
}
