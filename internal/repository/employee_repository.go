package repository

import (
	"errors"
	"sky-takeout-go/internal/model"
	"time"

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

func (r *EmployeeRepository) PageQuery(name string, page int, pageSize int) ([]model.Employee, int64, error) {
	var employees []model.Employee
	var total int64

	db := r.db.Model(&model.Employee{})

	if name != "" {
		db = db.Where("name LIKE ?", "%"+name+"%")
	} // 这里的name是相似查询

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize

	// 等价于 select employees from table where name like %name% ORDER BY create_time DESC LIMIT ? OFFSET ?;
	if err := db.Offset(offset).Limit(pageSize).Order("create_time DESC").Find(&employees).Error; err != nil {
		return nil, 0, err
	}

	return employees, total, nil
}

func (r *EmployeeRepository) ExistsByUsername(username string) (bool, error) {
	var count int64

	err := r.db.Model(&model.Employee{}).
		Where("username = ?", username).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *EmployeeRepository) ExistsByUsernameExcludeID(username string, id int64) (bool, error) {
	var count int64

	err := r.db.Model(&model.Employee{}).
		Where("username = ? AND id <> ?", username, id).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *EmployeeRepository) Save(employee *model.Employee) error {
	return r.db.Create(employee).Error
}

func (r *EmployeeRepository) FindByID(id int64) (*model.Employee, error) {
	var employee model.Employee

	err := r.db.Where("id = ?", id).First(&employee).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("员工不存在")
		}
		return nil, err
	}

	return &employee, nil
}

func (r *EmployeeRepository) Update(employee *model.Employee) error {
	return r.db.Model(&model.Employee{}).
		Where("id = ?", employee.ID).
		Updates(map[string]interface{}{
			"username":    employee.Username,
			"name":        employee.Name,
			"phone":       employee.Phone,
			"sex":         employee.Sex,
			"id_number":   employee.IDNumber,
			"update_time": employee.UpdateTime,
			"update_user": employee.UpdateUser,
		}).Error
}

func (r *EmployeeRepository) UpdateStatus(id int64, status int, updateUser int64) error {
	return r.db.Model(&model.Employee{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":      status,
			"update_time": time.Now(),
			"update_user": updateUser,
		}).Error
}

func (r *EmployeeRepository) DeleteByID(id int64) error {
	return r.db.Where("id = ?", id).Delete(&model.Employee{}).Error
}

func (r *EmployeeRepository) UpdatePassword(id int64, encodedPassword string, updateUser int64) error {
	return r.db.Model(&model.Employee{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"password":    encodedPassword,
			"update_time": time.Now(),
			"update_user": updateUser,
		}).Error
}
