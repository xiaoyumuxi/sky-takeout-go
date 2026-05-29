package cart

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

// Store 封装购物车的数据访问。
type Store struct {
	db *gorm.DB
}

// NewStore 创建购物车 Store。
func NewStore(db *gorm.DB) *Store { return &Store{db: db} }

// ErrItemNotFound 表示购物车项不存在。
var ErrItemNotFound = errors.New("购物车项不存在")

func (s *Store) Create(ctx context.Context, item *Item) error {
	return s.db.WithContext(ctx).Create(item).Error
}

func (s *Store) FindMatched(ctx context.Context, userID, dishID, setmealID int64, dishFlavor string) (*Item, error) {
	db := s.db.WithContext(ctx).Where("user_id = ?", userID)
	if dishID > 0 {
		db = db.Where("dish_id = ? AND dish_flavor = ?", dishID, dishFlavor)
	} else {
		db = db.Where("setmeal_id = ?", setmealID)
	}

	var item Item
	if err := db.First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrItemNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (s *Store) FindByIDAndUserID(ctx context.Context, id, userID int64) (*Item, error) {
	var item Item
	err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrItemNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (s *Store) ListByUserID(ctx context.Context, userID int64) ([]Item, error) {
	var items []Item
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).Order("create_time ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Store) UpdateNumber(ctx context.Context, id, userID int64, number int) error {
	return s.db.WithContext(ctx).Model(&Item{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("number", number).Error
}

func (s *Store) IncrementNumber(ctx context.Context, id, userID int64, delta int) error {
	return s.db.WithContext(ctx).Model(&Item{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("number", gorm.Expr("number + ?", delta)).Error
}

func (s *Store) Delete(ctx context.Context, id, userID int64) error {
	return s.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&Item{}).Error
}

func (s *Store) Clean(ctx context.Context, userID int64) error {
	return s.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&Item{}).Error
}
