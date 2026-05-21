package dto

type EmployeeLoginDTO struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type EmployeePageQueryDTO struct {
	Name     string `form:"name"`
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"` // 分页参数不是来自JSON的而是来自URL地址上的参数
}
