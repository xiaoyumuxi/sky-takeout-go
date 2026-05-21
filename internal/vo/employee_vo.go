package vo

// EmployeeLoginVO 是返回给前端的数据
type EmployeeLoginVO struct {
	ID       int64  `json:"id"`
	UserName string `json:"userName"`
	Name     string `json:"name"`
	Token    string `json:"token"`
}
