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
