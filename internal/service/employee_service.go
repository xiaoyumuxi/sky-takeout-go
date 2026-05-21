package service

import (
	"errors"
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/repository"
	"sky-takeout-go/internal/vo"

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
