package user

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"sky-takeout-go/internal/platform/auth"

	"github.com/redis/go-redis/v9"
)

var phoneRegexp = regexp.MustCompile(`^1[3-9]\d{9}$`)

type store interface {
	FindByOpenID(ctx context.Context, openID string) (*User, error)
	CreateUser(ctx context.Context, u *User) error
	CreateAddress(ctx context.Context, a *AddressBook) error
	ListAddress(ctx context.Context, userID int64) ([]AddressBook, error)
	FindAddressByIDAndUserID(ctx context.Context, id, userID int64) (*AddressBook, error)
	FindDefaultAddress(ctx context.Context, userID int64) (*AddressBook, error)
	UpdateAddress(ctx context.Context, a *AddressBook) error
	SetDefaultAddress(ctx context.Context, id, userID int64) error
	DeleteAddress(ctx context.Context, id, userID int64) error
}

// Service 实现用户登录与地址簿业务逻辑。
type Service struct {
	store store
	jwt   *auth.Manager
	redis *redis.Client
}

// NewService 创建用户 Service。
func NewService(s store, jwt *auth.Manager, rdb *redis.Client) *Service {
	return &Service{store: s, jwt: jwt, redis: rdb}
}

// Login 模拟微信登录：用户不存在则自动注册，签发并缓存令牌。
func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	openID := normalizeOpenID(req)
	if openID == "" {
		return nil, errors.New("登录凭证不能为空")
	}

	u, err := s.store.FindByOpenID(ctx, openID)
	if err != nil {
		if !errors.Is(err, ErrUserNotFound) {
			return nil, errors.New("查询用户失败")
		}
		u = &User{
			OpenID:     openID,
			Name:       strings.TrimSpace(req.Name),
			Phone:      strings.TrimSpace(req.Phone),
			Avatar:     strings.TrimSpace(req.Avatar),
			CreateTime: time.Now(),
		}
		if err := s.store.CreateUser(ctx, u); err != nil {
			return nil, errors.New("创建用户失败")
		}
	}

	token, err := s.jwt.GenerateUserToken(u.ID, u.OpenID)
	if err != nil {
		return nil, errors.New("token生成失败")
	}

	key := fmt.Sprintf("user:token:%d", u.ID)
	if err := s.redis.Set(ctx, key, token, 24*time.Hour).Err(); err != nil {
		return nil, errors.New("登录状态保存失败")
	}

	return &LoginResponse{ID: u.ID, OpenID: u.OpenID, Token: token}, nil
}

// SaveAddress 新增地址，若设为默认则同步设置。
func (s *Service) SaveAddress(ctx context.Context, req AddressRequest, userID int64) error {
	address, err := buildAddress(req, userID)
	if err != nil {
		return err
	}

	if err := s.store.CreateAddress(ctx, address); err != nil {
		return errors.New("新增地址失败")
	}
	if address.IsDefault == 1 {
		return s.store.SetDefaultAddress(ctx, address.ID, userID)
	}
	return nil
}

// ListAddress 查询用户地址列表。
func (s *Service) ListAddress(ctx context.Context, userID int64) ([]AddressBook, error) {
	addresses, err := s.store.ListAddress(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range addresses {
		addresses[i].Sex = sexForClient(addresses[i].Sex)
	}
	return addresses, nil
}

// GetAddress 查询单个地址。
func (s *Service) GetAddress(ctx context.Context, id, userID int64) (*AddressBook, error) {
	address, err := s.store.FindAddressByIDAndUserID(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	address.Sex = sexForClient(address.Sex)
	return address, nil
}

// GetDefaultAddress 查询默认地址。
func (s *Service) GetDefaultAddress(ctx context.Context, userID int64) (*AddressBook, error) {
	address, err := s.store.FindDefaultAddress(ctx, userID)
	if err != nil {
		return nil, err
	}
	address.Sex = sexForClient(address.Sex)
	return address, nil
}

// UpdateAddress 修改地址。
func (s *Service) UpdateAddress(ctx context.Context, req AddressRequest, userID int64) error {
	if req.ID <= 0 {
		return errors.New("地址ID错误")
	}
	if _, err := s.store.FindAddressByIDAndUserID(ctx, req.ID, userID); err != nil {
		return err
	}

	address, err := buildAddress(req, userID)
	if err != nil {
		return err
	}
	address.ID = req.ID

	if address.IsDefault == 1 {
		if err := s.store.SetDefaultAddress(ctx, address.ID, userID); err != nil {
			return errors.New("设置默认地址失败")
		}
	}
	if err := s.store.UpdateAddress(ctx, address); err != nil {
		return errors.New("修改地址失败")
	}
	return nil
}

// SetDefaultAddress 设置默认地址。
func (s *Service) SetDefaultAddress(ctx context.Context, id, userID int64) error {
	if _, err := s.store.FindAddressByIDAndUserID(ctx, id, userID); err != nil {
		return err
	}
	if err := s.store.SetDefaultAddress(ctx, id, userID); err != nil {
		return errors.New("设置默认地址失败")
	}
	return nil
}

// DeleteAddress 删除地址。
func (s *Service) DeleteAddress(ctx context.Context, id, userID int64) error {
	if _, err := s.store.FindAddressByIDAndUserID(ctx, id, userID); err != nil {
		return err
	}
	if err := s.store.DeleteAddress(ctx, id, userID); err != nil {
		return errors.New("删除地址失败")
	}
	return nil
}

func normalizeOpenID(req LoginRequest) string {
	if v := strings.TrimSpace(req.OpenID); v != "" {
		return v
	}
	if v := strings.TrimSpace(req.Code); v != "" {
		return "mock:" + v
	}
	if v := strings.TrimSpace(req.Phone); v != "" {
		return "phone:" + v
	}
	return ""
}

func buildAddress(req AddressRequest, userID int64) (*AddressBook, error) {
	consignee := strings.TrimSpace(req.Consignee)
	if consignee == "" {
		return nil, errors.New("收货人不能为空")
	}

	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		return nil, errors.New("手机号不能为空")
	}
	if !phoneRegexp.MatchString(phone) {
		return nil, errors.New("手机号格式错误")
	}

	sex, err := sexFromInput(req.Sex)
	if err != nil {
		return nil, err
	}

	detail := strings.TrimSpace(req.Detail)
	if detail == "" {
		return nil, errors.New("详细地址不能为空")
	}

	isDefault := 0
	if req.IsDefault == 1 {
		isDefault = 1
	}

	return &AddressBook{
		UserID:       userID,
		Consignee:    consignee,
		Sex:          sex,
		Phone:        phone,
		ProvinceCode: strings.TrimSpace(req.ProvinceCode),
		ProvinceName: strings.TrimSpace(req.ProvinceName),
		CityCode:     strings.TrimSpace(req.CityCode),
		CityName:     strings.TrimSpace(req.CityName),
		DistrictCode: strings.TrimSpace(req.DistrictCode),
		DistrictName: strings.TrimSpace(req.DistrictName),
		Detail:       detail,
		Label:        strings.TrimSpace(req.Label),
		IsDefault:    isDefault,
	}, nil
}

func sexFromInput(sex string) (string, error) {
	switch strings.TrimSpace(sex) {
	case "", "0", "男":
		return "0", nil
	case "1", "女":
		return "1", nil
	default:
		return "", errors.New("性别格式错误")
	}
}

func sexForClient(sex string) string {
	switch strings.TrimSpace(sex) {
	case "男":
		return "0"
	case "女":
		return "1"
	default:
		return sex
	}
}
