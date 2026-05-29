package employee

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// Store 封装员工表的数据访问。
type Store struct {
	db *gorm.DB
}

// NewStore 创建员工 Store。
func NewStore(db *gorm.DB) *Store { return &Store{db: db} }

// errNotFound 表示员工不存在，service 层据此返回带码错误。
var errNotFound = errors.New("员工不存在")

func (s *Store) FindByUsername(ctx context.Context, username string) (*Employee, error) {
	var e Employee
	err := s.db.WithContext(ctx).Where("username = ?", username).First(&e).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errNotFound
		}
		return nil, err
	}
	return &e, nil
}

func (s *Store) FindByID(ctx context.Context, id int64) (*Employee, error) {
	var e Employee
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&e).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errNotFound
		}
		return nil, err
	}
	return &e, nil
}

func (s *Store) PageQuery(ctx context.Context, name string, page, pageSize int) ([]Employee, int64, error) {
	db := s.db.WithContext(ctx).Model(&Employee{})
	if name != "" {
		db = db.Where("name LIKE ?", "%"+name+"%")
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var employees []Employee
	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("create_time DESC").Find(&employees).Error; err != nil {
		return nil, 0, err
	}
	return employees, total, nil
}

func (s *Store) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&Employee{}).Where("username = ?", username).Count(&count).Error
	return count > 0, err
}

func (s *Store) ExistsByUsernameExcludeID(ctx context.Context, username string, id int64) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&Employee{}).
		Where("username = ? AND id <> ?", username, id).Count(&count).Error
	return count > 0, err
}

func (s *Store) Create(ctx context.Context, e *Employee) error {
	return s.db.WithContext(ctx).Create(e).Error
}

func (s *Store) Update(ctx context.Context, e *Employee) error {
	return s.db.WithContext(ctx).Model(&Employee{}).
		Where("id = ?", e.ID).
		Updates(map[string]any{
			"username":    e.Username,
			"name":        e.Name,
			"phone":       e.Phone,
			"sex":         e.Sex,
			"id_number":   e.IDNumber,
			"update_time": e.UpdateTime,
			"update_user": e.UpdateUser,
		}).Error
}

func (s *Store) UpdateStatus(ctx context.Context, id int64, status int, updateUser int64) error {
	return s.db.WithContext(ctx).Model(&Employee{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":      status,
			"update_time": time.Now(),
			"update_user": updateUser,
		}).Error
}

func (s *Store) DeleteByID(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&Employee{}).Error
}

func (s *Store) UpdatePassword(ctx context.Context, id int64, encodedPassword string, updateUser int64) error {
	return s.db.WithContext(ctx).Model(&Employee{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"password":    encodedPassword,
			"update_time": time.Now(),
			"update_user": updateUser,
		}).Error
}
