package repository

import "sky-takeout-go/internal/model"

// EmployeeRepositoryInterface 员工仓储接口
type EmployeeRepositoryInterface interface {
	FindByUsername(username string) (*model.Employee, error)
	FindByID(id int64) (*model.Employee, error)
	Save(employee *model.Employee) error
	Update(employee *model.Employee) error
	UpdateStatus(id int64, status int, updateUser int64) error
	DeleteByID(id int64) error
	ExistsByUsername(username string) (bool, error)
	ExistsByUsernameExcludeID(username string, id int64) (bool, error)
	UpdatePassword(id int64, encodedPassword string, updateUser int64) error
	PageQuery(name string, page int, pageSize int) ([]model.Employee, int64, error)
}

// CategoryRepositoryInterface 分类仓储接口
type CategoryRepositoryInterface interface {
	Save(category *model.Category) error
	PageQuery(name string, categoryType int, page, pageSize int) ([]model.Category, int64, error)
	ListByType(categoryType int) ([]model.Category, error)
	FindByID(id int64) (*model.Category, error)
	ExistsByName(name string) (bool, error)
	ExistsByNameExcludeID(name string, id int64) (bool, error)
	Update(category *model.Category) error
	UpdateStatus(id int64, status int, updateUser int64) error
	DeleteByID(id int64) error
	CountDishByCategoryID(categoryID int64) (int64, error)
	CountSetmealByCategoryID(categoryID int64) (int64, error)
}
