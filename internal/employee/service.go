package employee

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"sky-takeout-go/internal/platform/auth"
	"sky-takeout-go/internal/platform/password"
	"sky-takeout-go/internal/platform/web"

	"github.com/redis/go-redis/v9"
)

const (
	superAdminID       int64 = 1
	superAdminUsername       = "admin"
)

var phoneRegexp = regexp.MustCompile(`^1[3-9]\d{9}$`)

// store 定义 Service 所需的数据访问行为（消费方接口）。
type store interface {
	FindByUsername(ctx context.Context, username string) (*Employee, error)
	FindByID(ctx context.Context, id int64) (*Employee, error)
	PageQuery(ctx context.Context, name string, page, pageSize int) ([]Employee, int64, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	ExistsByUsernameExcludeID(ctx context.Context, username string, id int64) (bool, error)
	Create(ctx context.Context, e *Employee) error
	Update(ctx context.Context, e *Employee) error
	UpdateStatus(ctx context.Context, id int64, status int, updateUser int64) error
	DeleteByID(ctx context.Context, id int64) error
	UpdatePassword(ctx context.Context, id int64, encodedPassword string, updateUser int64) error
}

// Service 实现员工业务逻辑。
type Service struct {
	store       store
	jwt         *auth.Manager
	redis       *redis.Client
	defaultPass string
}

// NewService 创建员工 Service。
func NewService(s store, jwt *auth.Manager, rdb *redis.Client, defaultPass string) *Service {
	return &Service{store: s, jwt: jwt, redis: rdb, defaultPass: defaultPass}
}

// Login 校验账号密码与状态，签发并缓存令牌。
func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	emp, err := s.store.FindByUsername(ctx, req.Username)
	if err != nil {
		return nil, web.NewError(web.CodeEmployeePwdWrong, "密码错误")
	}

	if !password.Matches(req.Password, emp.Password) {
		return nil, web.NewError(web.CodeEmployeePwdWrong, "密码错误")
	}

	if emp.Status == 0 {
		return nil, web.NewError(web.CodeEmployeeDisabled, "当前账号已禁用")
	}

	token, err := s.jwt.GenerateEmployeeToken(emp.ID, emp.Username)
	if err != nil {
		return nil, errors.New("token生成失败")
	}

	key := fmt.Sprintf("admin:token:%d", emp.ID)
	if err := s.redis.Set(ctx, key, token, 24*time.Hour).Err(); err != nil {
		return nil, errors.New("登录状态保存失败")
	}

	return &LoginResponse{ID: emp.ID, UserName: emp.Username, Name: emp.Name, Token: token}, nil
}

// PageQuery 分页查询员工。
func (s *Service) PageQuery(ctx context.Context, req PageQuery) (*web.Page, error) {
	page, pageSize := web.NormalizePage(req.Page, req.PageSize)

	employees, total, err := s.store.PageQuery(ctx, req.Name, page, pageSize)
	if err != nil {
		return nil, err
	}
	return web.NewPage(total, employees), nil
}

// Save 新增员工，使用默认密码。
func (s *Service) Save(ctx context.Context, req SaveRequest, currentUserID int64) error {
	if err := validateFields(req.Phone, req.Sex, req.IDNumber); err != nil {
		return err
	}

	exists, err := s.store.ExistsByUsername(ctx, req.Username)
	if err != nil {
		return errors.New("查询用户名失败")
	}
	if exists {
		return web.NewError(web.CodeEmployeeExist, "用户名已存在")
	}

	encoded, err := password.Encode(s.defaultPass)
	if err != nil {
		return errors.New("密码加密失败")
	}

	now := time.Now()
	emp := &Employee{
		Username:   req.Username,
		Name:       req.Name,
		Password:   encoded,
		Phone:      req.Phone,
		Sex:        req.Sex,
		IDNumber:   req.IDNumber,
		Status:     1,
		CreateTime: now,
		UpdateTime: now,
		CreateUser: currentUserID,
		UpdateUser: currentUserID,
	}
	if err := s.store.Create(ctx, emp); err != nil {
		return errors.New("新增员工失败")
	}
	return nil
}

// GetByID 根据 ID 查询员工。
func (s *Service) GetByID(ctx context.Context, id int64) (*Employee, error) {
	return s.store.FindByID(ctx, id)
}

// Update 修改员工信息。
func (s *Service) Update(ctx context.Context, req UpdateRequest, currentUserID int64) error {
	if err := validateFields(req.Phone, req.Sex, req.IDNumber); err != nil {
		return err
	}

	emp, err := s.store.FindByID(ctx, req.ID)
	if err != nil {
		return err
	}

	exists, err := s.store.ExistsByUsernameExcludeID(ctx, req.Username, req.ID)
	if err != nil {
		return errors.New("查询用户名失败")
	}
	if exists {
		return web.NewError(web.CodeEmployeeExist, "用户名已存在")
	}

	emp.Username = req.Username
	emp.Name = req.Name
	emp.Phone = req.Phone
	emp.Sex = req.Sex
	emp.IDNumber = req.IDNumber
	emp.UpdateTime = time.Now()
	emp.UpdateUser = currentUserID

	return s.store.Update(ctx, emp)
}

// UpdateStatus 启用/禁用员工，禁止禁用自己或超级管理员。
func (s *Service) UpdateStatus(ctx context.Context, id, currentUserID int64, status int) error {
	if status != 0 && status != 1 {
		return errors.New("状态参数非法，必须是0(禁用)或者1(启用)")
	}

	emp, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if status == 0 {
		if id == currentUserID {
			return web.NewError(web.CodeEmployeeSelfOp, "不允许操作自己的账号")
		}
		if isSuperAdmin(emp) {
			return web.NewError(web.CodeEmployeeSelfOp, "不能禁用超级管理员账号")
		}
	}

	return s.store.UpdateStatus(ctx, id, status, currentUserID)
}

// ToggleStatus 切换员工启用状态。
func (s *Service) ToggleStatus(ctx context.Context, id, currentUserID int64) error {
	emp, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}

	status := 1
	if emp.Status == 1 {
		status = 0
	}
	return s.UpdateStatus(ctx, id, currentUserID, status)
}

// Delete 删除员工，禁止删除自己或超级管理员。
func (s *Service) Delete(ctx context.Context, id, currentUserID int64) error {
	emp, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if id == currentUserID {
		return web.NewError(web.CodeEmployeeSelfOp, "不能删除当前登录账号")
	}
	if isSuperAdmin(emp) {
		return errors.New("不能删除超级管理员账号")
	}

	if err := s.store.DeleteByID(ctx, id); err != nil {
		return errors.New("删除员工失败")
	}
	return nil
}

// UpdatePassword 修改当前员工密码。
func (s *Service) UpdatePassword(ctx context.Context, employeeID int64, req PasswordRequest) error {
	oldPassword := req.oldPassword()
	newPassword := req.newPassword()

	if oldPassword == "" || newPassword == "" {
		return errors.New("原密码和新密码不能为空")
	}
	if len(newPassword) < 6 || len(newPassword) > 15 || strings.ContainsAny(newPassword, " \t\r\n") {
		return errors.New("新密码必须是6-15位非空字符")
	}

	emp, err := s.store.FindByID(ctx, employeeID)
	if err != nil {
		return err
	}

	if !password.Matches(oldPassword, emp.Password) {
		return web.NewError(web.CodeEmployeeOldPwdWrong, "原密码错误")
	}

	encoded, err := password.Encode(newPassword)
	if err != nil {
		return errors.New("密码加密失败")
	}

	if err := s.store.UpdatePassword(ctx, employeeID, encoded, employeeID); err != nil {
		return errors.New("修改密码失败")
	}
	return nil
}

// Current 返回当前登录员工信息。
func (s *Service) Current(ctx context.Context, employeeID int64) (*Employee, error) {
	return s.store.FindByID(ctx, employeeID)
}

// Logout 清除当前员工登录态。
func (s *Service) Logout(ctx context.Context, employeeID int64) error {
	key := fmt.Sprintf("admin:token:%d", employeeID)
	if err := s.redis.Del(ctx, key).Err(); err != nil {
		return errors.New("退出登录失败")
	}
	return nil
}

func validateFields(phone, sex, idNumber string) error {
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

func isSuperAdmin(e *Employee) bool {
	return e.ID == superAdminID || e.Username == superAdminUsername
}
