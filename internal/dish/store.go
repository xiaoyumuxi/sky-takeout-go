package dish

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// Store 封装菜品与口味的数据访问。
type Store struct {
	db *gorm.DB
}

// NewStore 创建菜品 Store。
func NewStore(db *gorm.DB) *Store { return &Store{db: db} }

var errNotFound = errors.New("菜品不存在")

func (s *Store) SaveWithFlavors(ctx context.Context, d *Dish, flavors []Flavor) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(d).Error; err != nil {
			return err
		}
		for i := range flavors {
			flavors[i].DishID = d.ID
		}
		if len(flavors) > 0 {
			if err := tx.Create(&flavors).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) PageQuery(ctx context.Context, name string, categoryID int64, status, page, pageSize int) ([]Dish, int64, error) {
	db := s.db.WithContext(ctx).Model(&Dish{})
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

	var dishes []Dish
	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("update_time DESC").Find(&dishes).Error; err != nil {
		return nil, 0, err
	}
	return dishes, total, nil
}

func (s *Store) FindByID(ctx context.Context, id int64) (*Dish, error) {
	var d Dish
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&d).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errNotFound
		}
		return nil, err
	}
	return &d, nil
}

func (s *Store) FindFlavorsByDishID(ctx context.Context, dishID int64) ([]Flavor, error) {
	var flavors []Flavor
	if err := s.db.WithContext(ctx).Where("dish_id = ?", dishID).Order("id ASC").Find(&flavors).Error; err != nil {
		return nil, err
	}
	return flavors, nil
}

func (s *Store) ListByCategoryID(ctx context.Context, categoryID int64) ([]Dish, error) {
	var dishes []Dish
	if err := s.db.WithContext(ctx).
		Where("category_id = ? AND status = ?", categoryID, 1).
		Order("update_time DESC").Find(&dishes).Error; err != nil {
		return nil, err
	}
	return dishes, nil
}

func (s *Store) ExistsByName(ctx context.Context, name string) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&Dish{}).Where("name = ?", name).Count(&count).Error
	return count > 0, err
}

func (s *Store) ExistsByNameExcludeID(ctx context.Context, name string, id int64) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&Dish{}).
		Where("name = ? AND id <> ?", name, id).Count(&count).Error
	return count > 0, err
}

func (s *Store) UpdateWithFlavors(ctx context.Context, d *Dish, flavors []Flavor) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Dish{}).
			Where("id = ?", d.ID).
			Updates(map[string]any{
				"name":        d.Name,
				"category_id": d.CategoryID,
				"price":       d.Price,
				"image":       d.Pic,
				"description": d.Detail,
				"update_time": d.UpdateTime,
				"update_user": d.UpdateUser,
			}).Error; err != nil {
			return err
		}
		if err := tx.Where("dish_id = ?", d.ID).Delete(&Flavor{}).Error; err != nil {
			return err
		}
		for i := range flavors {
			flavors[i].DishID = d.ID
		}
		if len(flavors) > 0 {
			if err := tx.Create(&flavors).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) UpdateStatus(ctx context.Context, id int64, status int, updateUser int64) error {
	return s.db.WithContext(ctx).Model(&Dish{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":      status,
			"update_time": time.Now(),
			"update_user": updateUser,
		}).Error
}

func (s *Store) DeleteByIDs(ctx context.Context, ids []int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("dish_id IN ?", ids).Delete(&Flavor{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id IN ?", ids).Delete(&Dish{}).Error; err != nil {
			return err
		}
		return nil
	})
}

func (s *Store) FindByIDs(ctx context.Context, ids []int64) ([]Dish, error) {
	var dishes []Dish
	if err := s.db.WithContext(ctx).Where("id IN ?", ids).Find(&dishes).Error; err != nil {
		return nil, err
	}
	return dishes, nil
}

func (s *Store) CountSetmealByDishIDs(ctx context.Context, ids []int64) (int64, error) {
	if !s.db.Migrator().HasTable("setmeal_dish") {
		return 0, nil
	}
	var count int64
	err := s.db.WithContext(ctx).Table("setmeal_dish").Where("dish_id IN ?", ids).Count(&count).Error
	return count, err
}
