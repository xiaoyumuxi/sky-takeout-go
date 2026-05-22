package repository

import (
	"errors"
	"sky-takeout-go/internal/model"
	"time"

	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{
		db: db,
	}
}

func (r *CategoryRepository) Save(category *model.Category) error {
	return r.db.Create(category).Error
}

func (r *CategoryRepository) PageQuery(name string, categoryType int, page int, pageSize int) ([]model.Category, int64, error) {
	var categories []model.Category
	var total int64

	db := r.db.Model(&model.Category{})
	if name != "" {
		db = db.Where("name LIKE ?", "%"+name+"%")
	}
	if categoryType != 0 {
		db = db.Where("type = ?", categoryType)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Offset(offset).
		Limit(pageSize).
		Order("sort ASC, update_time DESC").
		Find(&categories).Error; err != nil {
		return nil, 0, err
	}

	return categories, total, nil
}

func (r *CategoryRepository) ListByType(categoryType int) ([]model.Category, error) {
	var categories []model.Category

	db := r.db.Model(&model.Category{}).Where("status = ?", 1)
	if categoryType != 0 {
		db = db.Where("type = ?", categoryType)
	}

	if err := db.Order("sort ASC, update_time DESC").Find(&categories).Error; err != nil {
		return nil, err
	}

	return categories, nil
}

func (r *CategoryRepository) FindByID(id int64) (*model.Category, error) {
	var category model.Category

	err := r.db.Where("id = ?", id).First(&category).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("分类不存在")
		}
		return nil, err
	}

	return &category, nil
}

func (r *CategoryRepository) ExistsByName(name string) (bool, error) {
	var count int64

	err := r.db.Model(&model.Category{}).
		Where("name = ?", name).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *CategoryRepository) ExistsByNameExcludeID(name string, id int64) (bool, error) {
	var count int64

	err := r.db.Model(&model.Category{}).
		Where("name = ? AND id <> ?", name, id).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *CategoryRepository) Update(category *model.Category) error {
	return r.db.Model(&model.Category{}).
		Where("id = ?", category.ID).
		Updates(map[string]interface{}{
			"name":        category.Name,
			"type":        category.Type,
			"sort":        category.Sort,
			"update_time": category.UpdateTime,
			"update_user": category.UpdateUser,
		}).Error
}

func (r *CategoryRepository) UpdateStatus(id int64, status int, updateUser int64) error {
	return r.db.Model(&model.Category{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":      status,
			"update_time": time.Now(),
			"update_user": updateUser,
		}).Error
}

func (r *CategoryRepository) DeleteByID(id int64) error {
	return r.db.Where("id = ?", id).Delete(&model.Category{}).Error
}

func (r *CategoryRepository) CountDishByCategoryID(categoryID int64) (int64, error) {
	if !r.db.Migrator().HasTable("dish") {
		return 0, nil
	}

	var count int64
	err := r.db.Table("dish").
		Where("category_id = ?", categoryID).
		Count(&count).Error
	return count, err
}

func (r *CategoryRepository) CountSetmealByCategoryID(categoryID int64) (int64, error) {
	if !r.db.Migrator().HasTable("setmeal") {
		return 0, nil
	}

	var count int64
	err := r.db.Table("setmeal").
		Where("category_id = ?", categoryID).
		Count(&count).Error
	return count, err
}
