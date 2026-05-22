package repository

import (
	"errors"
	"sky-takeout-go/internal/model"
	"time"

	"gorm.io/gorm"
)

type SetmealRepository struct {
	db *gorm.DB
}

func NewSetmealRepository(db *gorm.DB) *SetmealRepository {
	return &SetmealRepository{
		db: db,
	}
}

func (r *SetmealRepository) SaveWithDishes(setmeal *model.Setmeal, dishes []model.SetmealDish) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(setmeal).Error; err != nil {
			return err
		}

		for i := range dishes {
			dishes[i].SetmealID = setmeal.ID
		}

		if len(dishes) > 0 {
			if err := tx.Create(&dishes).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *SetmealRepository) PageQuery(name string, categoryID int64, status int, page int, pageSize int) ([]model.Setmeal, int64, error) {
	var setmeals []model.Setmeal
	var total int64

	db := r.db.Model(&model.Setmeal{})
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
		Find(&setmeals).Error; err != nil {
		return nil, 0, err
	}

	return setmeals, total, nil
}

func (r *SetmealRepository) FindByID(id int64) (*model.Setmeal, error) {
	var setmeal model.Setmeal

	err := r.db.Where("id = ?", id).First(&setmeal).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("套餐不存在")
		}
		return nil, err
	}

	return &setmeal, nil
}

func (r *SetmealRepository) FindDishesBySetmealID(setmealID int64) ([]model.SetmealDish, error) {
	var dishes []model.SetmealDish

	if err := r.db.Where("setmeal_id = ?", setmealID).Order("id ASC").Find(&dishes).Error; err != nil {
		return nil, err
	}

	return dishes, nil
}

func (r *SetmealRepository) ListByCategoryID(categoryID int64) ([]model.Setmeal, error) {
	var setmeals []model.Setmeal

	if err := r.db.Where("category_id = ? AND status = ?", categoryID, 1).
		Order("update_time DESC").
		Find(&setmeals).Error; err != nil {
		return nil, err
	}

	return setmeals, nil
}

func (r *SetmealRepository) ExistsByName(name string) (bool, error) {
	var count int64

	err := r.db.Model(&model.Setmeal{}).
		Where("name = ?", name).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *SetmealRepository) ExistsByNameExcludeID(name string, id int64) (bool, error) {
	var count int64

	err := r.db.Model(&model.Setmeal{}).
		Where("name = ? AND id <> ?", name, id).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *SetmealRepository) UpdateWithDishes(setmeal *model.Setmeal, dishes []model.SetmealDish) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Setmeal{}).
			Where("id = ?", setmeal.ID).
			Updates(map[string]interface{}{
				"name":        setmeal.Name,
				"category_id": setmeal.CategoryID,
				"price":       setmeal.Price,
				"status":      setmeal.Status,
				"image":       setmeal.Pic,
				"description": setmeal.Detail,
				"update_time": setmeal.UpdateTime,
				"update_user": setmeal.UpdateUser,
			}).Error; err != nil {
			return err
		}

		if err := tx.Where("setmeal_id = ?", setmeal.ID).Delete(&model.SetmealDish{}).Error; err != nil {
			return err
		}

		for i := range dishes {
			dishes[i].SetmealID = setmeal.ID
		}

		if len(dishes) > 0 {
			if err := tx.Create(&dishes).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *SetmealRepository) UpdateStatus(id int64, status int, updateUser int64) error {
	return r.db.Model(&model.Setmeal{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":      status,
			"update_time": time.Now(),
			"update_user": updateUser,
		}).Error
}

func (r *SetmealRepository) FindByIDs(ids []int64) ([]model.Setmeal, error) {
	var setmeals []model.Setmeal

	if err := r.db.Where("id IN ?", ids).Find(&setmeals).Error; err != nil {
		return nil, err
	}

	return setmeals, nil
}

func (r *SetmealRepository) DeleteByIDs(ids []int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("setmeal_id IN ?", ids).Delete(&model.SetmealDish{}).Error; err != nil {
			return err
		}

		if err := tx.Where("id IN ?", ids).Delete(&model.Setmeal{}).Error; err != nil {
			return err
		}

		return nil
	})
}
