package setmeal

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// Store 封装套餐与套餐菜品关系的数据访问。
type Store struct {
	db *gorm.DB
}

// NewStore 创建套餐 Store。
func NewStore(db *gorm.DB) *Store { return &Store{db: db} }

var errNotFound = errors.New("套餐不存在")

func (s *Store) SaveWithDishes(ctx context.Context, m *Setmeal, dishes []Dish) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(m).Error; err != nil {
			return err
		}
		for i := range dishes {
			dishes[i].SetmealID = m.ID
		}
		if len(dishes) > 0 {
			if err := tx.Create(&dishes).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) PageQuery(ctx context.Context, name string, categoryID int64, status, page, pageSize int) ([]Setmeal, int64, error) {
	db := s.db.WithContext(ctx).Model(&Setmeal{})
	if name != "" {
		db = db.Where("name LIKE ?", "%"+name+"%")
	}
	if categoryID != 0 {
		db = db.Where("category_id = ?", categoryID)
	}
	if status != -1 {
		db = db.Where("status = ?", status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var setmeals []Setmeal
	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("update_time DESC").Find(&setmeals).Error; err != nil {
		return nil, 0, err
	}
	return setmeals, total, nil
}

func (s *Store) FindByID(ctx context.Context, id int64) (*Setmeal, error) {
	var m Setmeal
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (s *Store) FindDishesBySetmealID(ctx context.Context, setmealID int64) ([]Dish, error) {
	var dishes []Dish
	if err := s.db.WithContext(ctx).Where("setmeal_id = ?", setmealID).Order("id ASC").Find(&dishes).Error; err != nil {
		return nil, err
	}
	return dishes, nil
}

func (s *Store) ListByCategoryID(ctx context.Context, categoryID int64) ([]Setmeal, error) {
	var setmeals []Setmeal
	if err := s.db.WithContext(ctx).
		Where("category_id = ? AND status = ?", categoryID, 1).
		Order("update_time DESC").Find(&setmeals).Error; err != nil {
		return nil, err
	}
	return setmeals, nil
}

func (s *Store) ExistsByName(ctx context.Context, name string) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&Setmeal{}).Where("name = ?", name).Count(&count).Error
	return count > 0, err
}

func (s *Store) ExistsByNameExcludeID(ctx context.Context, name string, id int64) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&Setmeal{}).
		Where("name = ? AND id <> ?", name, id).Count(&count).Error
	return count > 0, err
}

func (s *Store) UpdateWithDishes(ctx context.Context, m *Setmeal, dishes []Dish) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Setmeal{}).
			Where("id = ?", m.ID).
			Updates(map[string]any{
				"name":        m.Name,
				"category_id": m.CategoryID,
				"price":       m.Price,
				"status":      m.Status,
				"image":       m.Pic,
				"description": m.Detail,
				"update_time": m.UpdateTime,
				"update_user": m.UpdateUser,
			}).Error; err != nil {
			return err
		}
		if err := tx.Where("setmeal_id = ?", m.ID).Delete(&Dish{}).Error; err != nil {
			return err
		}
		for i := range dishes {
			dishes[i].SetmealID = m.ID
		}
		if len(dishes) > 0 {
			if err := tx.Create(&dishes).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) UpdateStatus(ctx context.Context, id int64, status int, updateUser int64) error {
	return s.db.WithContext(ctx).Model(&Setmeal{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":      status,
			"update_time": time.Now(),
			"update_user": updateUser,
		}).Error
}

func (s *Store) FindByIDs(ctx context.Context, ids []int64) ([]Setmeal, error) {
	var setmeals []Setmeal
	if err := s.db.WithContext(ctx).Where("id IN ?", ids).Find(&setmeals).Error; err != nil {
		return nil, err
	}
	return setmeals, nil
}

func (s *Store) DeleteByIDs(ctx context.Context, ids []int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("setmeal_id IN ?", ids).Delete(&Dish{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id IN ?", ids).Delete(&Setmeal{}).Error; err != nil {
			return err
		}
		return nil
	})
}
