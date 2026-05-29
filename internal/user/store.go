package user

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

// Store 封装用户与地址簿的数据访问。
type Store struct {
	db *gorm.DB
}

// NewStore 创建用户 Store。
func NewStore(db *gorm.DB) *Store { return &Store{db: db} }

// ErrUserNotFound 表示用户不存在。
var ErrUserNotFound = errors.New("用户不存在")

func (s *Store) FindByOpenID(ctx context.Context, openID string) (*User, error) {
	var u User
	err := s.db.WithContext(ctx).Where("openid = ?", openID).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (s *Store) CreateUser(ctx context.Context, u *User) error {
	return s.db.WithContext(ctx).Create(u).Error
}

// === 地址簿 ===

func (s *Store) CreateAddress(ctx context.Context, a *AddressBook) error {
	return s.db.WithContext(ctx).Create(a).Error
}

func (s *Store) ListAddress(ctx context.Context, userID int64) ([]AddressBook, error) {
	var addresses []AddressBook
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("is_default DESC, id DESC").Find(&addresses).Error; err != nil {
		return nil, err
	}
	return addresses, nil
}

func (s *Store) FindAddressByIDAndUserID(ctx context.Context, id, userID int64) (*AddressBook, error) {
	var a AddressBook
	err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&a).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("地址不存在")
		}
		return nil, err
	}
	return &a, nil
}

func (s *Store) FindDefaultAddress(ctx context.Context, userID int64) (*AddressBook, error) {
	var a AddressBook
	err := s.db.WithContext(ctx).Where("user_id = ? AND is_default = ?", userID, 1).First(&a).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("默认地址不存在")
		}
		return nil, err
	}
	return &a, nil
}

func (s *Store) UpdateAddress(ctx context.Context, a *AddressBook) error {
	return s.db.WithContext(ctx).Model(&AddressBook{}).
		Where("id = ? AND user_id = ?", a.ID, a.UserID).
		Updates(map[string]any{
			"consignee":     a.Consignee,
			"sex":           a.Sex,
			"phone":         a.Phone,
			"province_code": a.ProvinceCode,
			"province_name": a.ProvinceName,
			"city_code":     a.CityCode,
			"city_name":     a.CityName,
			"district_code": a.DistrictCode,
			"district_name": a.DistrictName,
			"detail":        a.Detail,
			"label":         a.Label,
			"is_default":    a.IsDefault,
		}).Error
}

func (s *Store) SetDefaultAddress(ctx context.Context, id, userID int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&AddressBook{}).Where("user_id = ?", userID).Update("is_default", 0).Error; err != nil {
			return err
		}
		if err := tx.Model(&AddressBook{}).Where("id = ? AND user_id = ?", id, userID).Update("is_default", 1).Error; err != nil {
			return err
		}
		return nil
	})
}

func (s *Store) DeleteAddress(ctx context.Context, id, userID int64) error {
	return s.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&AddressBook{}).Error
}
