package service

import (
	"errors"
	"sky-takeout-go/internal/config"
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/model"
	"sky-takeout-go/internal/repository"
	"sky-takeout-go/internal/vo"
	"sky-takeout-go/pkg/password"
	"time"

	jwtUtil "sky-takeout-go/pkg/jwt"
)

type EmployeeService struct {
	employeeRepository *repository.EmployeeRepository
}

func NewEmployeeService(employeeRepository *repository.EmployeeRepository) *EmployeeService {
	return &EmployeeService{
		employeeRepository: employeeRepository,
	}
}

func (s *EmployeeService) Login(req dto.EmployeeLoginDTO) (*vo.EmployeeLoginVO, error) {
	if req.Username != "admin" || req.Password != "123456" {
		return nil, errors.New("用户名或密码错误")
	}

	token, err := jwtUtil.GenerateToken(1, req.Username)
	if err != nil {
		return nil, errors.New("token生成失败")
	}

	return &vo.EmployeeLoginVO{
		ID:       1,
		UserName: "admin",
		Name:     "管理员",
		Token:    token,
	}, nil
}

func (s *EmployeeService) PageQuery(req dto.EmployeePageQueryDTO) (*vo.PageResult, error) {
	if req.Page <= 0 {
		req.Page = 1
	}

	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	employees, total, err := s.employeeRepository.PageQuery(req.Name, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &vo.PageResult{
		Total:   total,
		Records: employees,
	}, nil
}

func (s *EmployeeService) Save(req dto.EmployeeSaveDTO, currentUserID int64) error {
	exists, err := s.employeeRepository.ExistsByUsername(req.Username)
	if err != nil {
		return errors.New("查询用户名失败")
	}

	if exists {
		return errors.New("用户名已存在")
	}

	now := time.Now()

	encodedPassword, err := password.Encode(config.Cfg.EmployeeDefaultPassword)
	if err != nil {
		return errors.New("密码加密失败")
	}

	employee := &model.Employee{
		Username:   req.Username,
		Name:       req.Name,
		Password:   encodedPassword,
		Phone:      req.Phone,
		Sex:        req.Sex,
		IDNumber:   req.IDNumber,
		Status:     1,
		CreateTime: now,
		UpdateTime: now,
		CreateUser: currentUserID,
		UpdateUser: currentUserID,
	}

	if err := s.employeeRepository.Save(employee); err != nil {
		return errors.New("新增员工失败")
	}

	return nil
}

func (s *EmployeeService) GetByID(id int64) (*model.Employee, error) {
	return s.employeeRepository.FindByID(id)
}

func (s *EmployeeService) Update(req dto.EmployeeUpdateDTO, currentUserID int64) error {
	employee, err := s.employeeRepository.FindByID(req.ID)
	if err != nil {
		return err
	}

	employee.Username = req.Username
	employee.Name = req.Name
	employee.Phone = req.Phone
	employee.Sex = req.Sex
	employee.IDNumber = req.IDNumber
	employee.UpdateTime = time.Now()
	employee.UpdateUser = currentUserID

	return s.employeeRepository.Update(employee)
}

func (s *EmployeeService) UpdateStatus(id int64, status int, currentUserID int64) error {
	if status != 0 && status != 1 {
		return errors.New("状态参数非法，必须是0(禁用)或者1(启用)")
	}

	_, err := s.employeeRepository.FindByID(id)
	if err != nil {
		return err
	}

	return s.employeeRepository.UpdateStatus(id, status, currentUserID)
}
