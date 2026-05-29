package category

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// Store 封装分类表的数据访问。
type Store struct {
	db *gorm.DB
}

// NewStore 创建分类 Store。
func NewStore(db *gorm.DB) *Store { return &Store{db: db} }

var errNotFound = errors.New("分类不存在")

func (s *Store) Create(ctx context.Context, c *Category) error {
	return s.db.WithContext(ctx).Create(c).Error
}

func (s *Store) PageQuery(ctx context.Context, name string, categoryType, page, pageSize int) ([]Category, int64, error) {
	db := s.db.WithContext(ctx).Model(&Category{})
	if name != "" {
		db = db.Where("name LIKE ?", "%"+name+"%")
	}
	if categoryType != 0 {
		db = db.Where("type = ?", categoryType)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var categories []Category
	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("sort ASC, update_time DESC").Find(&categories).Error; err != nil {
		return nil, 0, err
	}
	return categories, total, nil
}

func (s *Store) ListByType(ctx context.Context, categoryType int) ([]Category, error) {
	db := s.db.WithContext(ctx).Model(&Category{}).Where("status = ?", 1)
	if categoryType != 0 {
		db = db.Where("type = ?", categoryType)
	}

	var categories []Category
	if err := db.Order("sort ASC, update_time DESC").Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (s *Store) FindByID(ctx context.Context, id int64) (*Category, error) {
	var c Category
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&c).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (s *Store) ExistsByName(ctx context.Context, name string) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&Category{}).Where("name = ?", name).Count(&count).Error
	return count > 0, err
}

func (s *Store) ExistsByNameExcludeID(ctx context.Context, name string, id int64) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&Category{}).
		Where("name = ? AND id <> ?", name, id).Count(&count).Error
	return count > 0, err
}

func (s *Store) Update(ctx context.Context, c *Category) error {
	return s.db.WithContext(ctx).Model(&Category{}).
		Where("id = ?", c.ID).
		Updates(map[string]any{
			"name":        c.Name,
			"type":        c.Type,
			"sort":        c.Sort,
			"update_time": c.UpdateTime,
			"update_user": c.UpdateUser,
		}).Error
}

func (s *Store) UpdateStatus(ctx context.Context, id int64, status int, updateUser int64) error {
	return s.db.WithContext(ctx).Model(&Category{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":      status,
			"update_time": time.Now(),
			"update_user": updateUser,
		}).Error
}

func (s *Store) DeleteByID(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&Category{}).Error
}

func (s *Store) CountDishByCategoryID(ctx context.Context, categoryID int64) (int64, error) {
	if !s.db.Migrator().HasTable("dish") {
		return 0, nil
	}
	var count int64
	err := s.db.WithContext(ctx).Table("dish").Where("category_id = ?", categoryID).Count(&count).Error
	return count, err
}

func (s *Store) CountSetmealByCategoryID(ctx context.Context, categoryID int64) (int64, error) {
	if !s.db.Migrator().HasTable("setmeal") {
		return 0, nil
	}
	var count int64
	err := s.db.WithContext(ctx).Table("setmeal").Where("category_id = ?", categoryID).Count(&count).Error
	return count, err
}
