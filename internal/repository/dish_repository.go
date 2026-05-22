package repository

import (
	"errors"
	"sky-takeout-go/internal/model"
	"time"

	"gorm.io/gorm"
)

type DishRepository struct {
	db *gorm.DB
}

func NewDishRepository(db *gorm.DB) *DishRepository {
	return &DishRepository{
		db: db,
	}
}

func (r *DishRepository) SaveWithFlavors(dish *model.Dish, flavors []model.DishFlavor) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(dish).Error; err != nil {
			return err
		}

		for i := range flavors {
			flavors[i].DishID = dish.ID
		}

		if len(flavors) > 0 {
			if err := tx.Create(&flavors).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *DishRepository) PageQuery(name string, categoryID int64, status int, page int, pageSize int) ([]model.Dish, int64, error) {
	var dishes []model.Dish
	var total int64

	db := r.db.Model(&model.Dish{})
	if name != "" {
		db = db.Where("name LIKE ?", "%"+name+"%")
	}
	if categoryID != 0 {
		db = db.Where("category_id = ?", categoryID)
	}
	if status != -1 {
		db = db.Where("status = ?", status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Offset(offset).
		Limit(pageSize).
		Order("update_time DESC").
		Find(&dishes).Error; err != nil {
		return nil, 0, err
	}

	return dishes, total, nil
}

func (r *DishRepository) FindByID(id int64) (*model.Dish, error) {
	var dish model.Dish

	err := r.db.Where("id = ?", id).First(&dish).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("菜品不存在")
		}
		return nil, err
	}

	return &dish, nil
}

func (r *DishRepository) FindFlavorsByDishID(dishID int64) ([]model.DishFlavor, error) {
	var flavors []model.DishFlavor

	if err := r.db.Where("dish_id = ?", dishID).Order("id ASC").Find(&flavors).Error; err != nil {
		return nil, err
	}

	return flavors, nil
}

func (r *DishRepository) ListByCategoryID(categoryID int64) ([]model.Dish, error) {
	var dishes []model.Dish

	if err := r.db.Where("category_id = ? AND status = ?", categoryID, 1).
		Order("update_time DESC").
		Find(&dishes).Error; err != nil {
		return nil, err
	}

	return dishes, nil
}

func (r *DishRepository) ExistsByName(name string) (bool, error) {
	var count int64

	err := r.db.Model(&model.Dish{}).
		Where("name = ?", name).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *DishRepository) ExistsByNameExcludeID(name string, id int64) (bool, error) {
	var count int64

	err := r.db.Model(&model.Dish{}).
		Where("name = ? AND id <> ?", name, id).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *DishRepository) UpdateWithFlavors(dish *model.Dish, flavors []model.DishFlavor) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Dish{}).
			Where("id = ?", dish.ID).
			Updates(map[string]interface{}{
				"name":        dish.Name,
				"category_id": dish.CategoryID,
				"price":       dish.Price,
				"image":       dish.Pic,
				"description": dish.Detail,
				"update_time": dish.UpdateTime,
				"update_user": dish.UpdateUser,
			}).Error; err != nil {
			return err
		}

		if err := tx.Where("dish_id = ?", dish.ID).Delete(&model.DishFlavor{}).Error; err != nil {
			return err
		}

		for i := range flavors {
			flavors[i].DishID = dish.ID
		}

		if len(flavors) > 0 {
			if err := tx.Create(&flavors).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *DishRepository) UpdateStatus(id int64, status int, updateUser int64) error {
	return r.db.Model(&model.Dish{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":      status,
			"update_time": time.Now(),
			"update_user": updateUser,
		}).Error
}

func (r *DishRepository) DeleteByIDs(ids []int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("dish_id IN ?", ids).Delete(&model.DishFlavor{}).Error; err != nil {
			return err
		}

		if err := tx.Where("id IN ?", ids).Delete(&model.Dish{}).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *DishRepository) FindByIDs(ids []int64) ([]model.Dish, error) {
	var dishes []model.Dish

	if err := r.db.Where("id IN ?", ids).Find(&dishes).Error; err != nil {
		return nil, err
	}

	return dishes, nil
}

func (r *DishRepository) CountSetmealByDishIDs(ids []int64) (int64, error) {
	if !r.db.Migrator().HasTable("setmeal_dish") {
		return 0, nil
	}

	var count int64
	err := r.db.Table("setmeal_dish").
		Where("dish_id IN ?", ids).
		Count(&count).Error
	return count, err
}
