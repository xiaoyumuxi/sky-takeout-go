package repository

import (
	"errors"
	"sky-takeout-go/internal/model"

	"gorm.io/gorm"
)

type EmployeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) *EmployeeRepository {
	return &EmployeeRepository{
		db: db,
	}
}

func (r *EmployeeRepository) FindByUsername(username string) (*model.Employee, error) {
	var employee model.Employee

	// Grom 自动处理语句转换问题,基本上类似select employee from table where username = username;
	err := r.db.Where("username = ?", username).First(&employee).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("员工不存在")
		}
		return nil, err
	}

	return &employee, nil
}
