package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sky-takeout-go/internal/config"
	"sky-takeout-go/internal/database"
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/model"
	"sky-takeout-go/internal/repository"
	"sky-takeout-go/internal/utils/errorcode"
	"sky-takeout-go/internal/utils/password"
	"sky-takeout-go/internal/vo"
	"strings"
	"time"

	jwtUtil "sky-takeout-go/internal/utils/jwt"
)

const (
	superAdminID       int64 = 1
	superAdminUsername       = "admin"
)

var phoneRegexp = regexp.MustCompile(`^1[3-9]\d{9}$`)

type EmployeeService struct {
	employeeRepository repository.EmployeeRepositoryInterface
}

func NewEmployeeService(employeeRepository repository.EmployeeRepositoryInterface) *EmployeeService {
	return &EmployeeService{
		employeeRepository: employeeRepository,
	}
}

func (s *EmployeeService) Login(req dto.EmployeeLoginDTO) (*vo.EmployeeLoginVO, error) {
	employee, err := s.employeeRepository.FindByUsername(req.Username)
	if err != nil {
		return nil, errorcode.ErrEmployeePwdWrong
	}

	if !password.Matches(req.Password, employee.Password) {
		return nil, errorcode.ErrEmployeePwdWrong
	}

	if employee.Status == 0 {
		return nil, errorcode.ErrEmployeeDisabled
	}

	token, err := jwtUtil.GenerateToken(employee.ID, employee.Username)
	if err != nil {
		return nil, errors.New("token生成失败")
	}

	key := fmt.Sprintf("admin:token:%d", employee.ID)
	err = database.RedisClient.Set(context.Background(), key, token, 24*time.Hour).Err()
	if err != nil {
		return nil, errors.New("登录状态保存失败")
	}

	return &vo.EmployeeLoginVO{
		ID:       employee.ID,
		UserName: employee.Username,
		Name:     employee.Name,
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
	if err := validateEmployeeFields(req.Phone, req.Sex, req.IDNumber); err != nil {
		return err
	}

	exists, err := s.employeeRepository.ExistsByUsername(req.Username)
	if err != nil {
		return errors.New("查询用户名失败")
	}

	if exists {
		return errorcode.ErrEmployeeExist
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
	if err := validateEmployeeFields(req.Phone, req.Sex, req.IDNumber); err != nil {
		return err
	}

	employee, err := s.employeeRepository.FindByID(req.ID)
	if err != nil {
		return err
	}

	exists, err := s.employeeRepository.ExistsByUsernameExcludeID(req.Username, req.ID)
	if err != nil {
		return errors.New("查询用户名失败")
	}

	if exists {
		return errorcode.ErrEmployeeExist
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

	employee, err := s.employeeRepository.FindByID(id)
	if err != nil {
		return err
	}

	if status == 0 {
		if id == currentUserID {
			return errorcode.ErrEmployeeSelfOp
		}

		if isSuperAdmin(employee) {
			return errorcode.New(errorcode.CodeEmployeeSelfOp, "不能禁用超级管理员账号")
		}
	}

	return s.employeeRepository.UpdateStatus(id, status, currentUserID)
}

func (s *EmployeeService) ToggleStatus(id int64, currentUserID int64) error {
	employee, err := s.employeeRepository.FindByID(id)
	if err != nil {
		return err
	}

	status := 1
	if employee.Status == 1 {
		status = 0
	}

	return s.UpdateStatus(id, status, currentUserID)
}

func (s *EmployeeService) Delete(id int64, currentUserID int64) error {
	employee, err := s.employeeRepository.FindByID(id)
	if err != nil {
		return err
	}

	if id == currentUserID {
		return errorcode.New(errorcode.CodeEmployeeSelfOp, "不能删除当前登录账号")
	}

	if isSuperAdmin(employee) {
		return errors.New("不能删除超级管理员账号")
	}

	if err := s.employeeRepository.DeleteByID(id); err != nil {
		return errors.New("删除员工失败")
	}

	return nil
}

func (s *EmployeeService) UpdatePassword(employeeID int64, req dto.EmployeePasswordDTO) error {
	oldPassword := normalizeOldPassword(req)
	newPassword := normalizeNewPassword(req)

	if oldPassword == "" || newPassword == "" {
		return errors.New("原密码和新密码不能为空")
	}

	if len(newPassword) < 6 || len(newPassword) > 15 || strings.ContainsAny(newPassword, " \t\r\n") {
		return errors.New("新密码必须是6-15位非空字符")
	}

	employee, err := s.employeeRepository.FindByID(employeeID)
	if err != nil {
		return err
	}

	if !password.Matches(oldPassword, employee.Password) {
		return errorcode.ErrEmployeeOldPwdWrong
	}

	encodedPassword, err := password.Encode(newPassword)
	if err != nil {
		return errors.New("密码加密失败")
	}

	if err := s.employeeRepository.UpdatePassword(employeeID, encodedPassword, employeeID); err != nil {
		return errors.New("修改密码失败")
	}

	return nil
}

func (s *EmployeeService) Current(employeeID int64) (*model.Employee, error) {
	return s.employeeRepository.FindByID(employeeID)
}

func (s *EmployeeService) Logout(employeeID int64) error {
	key := fmt.Sprintf("admin:token:%d", employeeID)

	if err := database.RedisClient.Del(context.Background(), key).Err(); err != nil {
		return errors.New("退出登录失败")
	}

	return nil
}

func validateEmployeeFields(phone string, sex string, idNumber string) error {
	if phone != "" && !phoneRegexp.MatchString(phone) {
		return errors.New("手机号格式错误")
	}

	if sex != "" && sex != "男" && sex != "女" {
		return errors.New("性别格式错误")
	}

	if idNumber != "" && !isValidIDNumber(idNumber) {
		return errors.New("身份证号格式错误")
	}

	return nil
}

func isValidIDNumber(idNumber string) bool {
	idNumber = strings.ToUpper(idNumber)
	if len(idNumber) != 18 {
		return false
	}

	for i := 0; i < 17; i++ {
		if idNumber[i] < '0' || idNumber[i] > '9' {
			return false
		}
	}

	last := idNumber[17]
	if (last < '0' || last > '9') && last != 'X' {
		return false
	}

	if _, err := time.Parse("20060102", idNumber[6:14]); err != nil {
		return false
	}

	return true
}

func isSuperAdmin(employee *model.Employee) bool {
	return employee.ID == superAdminID || employee.Username == superAdminUsername
}

func normalizeOldPassword(req dto.EmployeePasswordDTO) string {
	if req.OldPassword != "" {
		return req.OldPassword
	}
	return req.OldPwd
}

func normalizeNewPassword(req dto.EmployeePasswordDTO) string {
	if req.NewPassword != "" {
		return req.NewPassword
	}
	return req.NewPwd
}
