package repository

import (
	"errors"
	"sky-takeout-go/internal/model"

	"gorm.io/gorm"
)

type ShoppingCartRepository struct {
	db *gorm.DB
}

func NewShoppingCartRepository(db *gorm.DB) *ShoppingCartRepository {
	return &ShoppingCartRepository{
		db: db,
	}
}

func (r *ShoppingCartRepository) Save(cart *model.ShoppingCart) error {
	return r.db.Create(cart).Error
}

func (r *ShoppingCartRepository) FindMatched(userID int64, dishID int64, setmealID int64, dishFlavor string) (*model.ShoppingCart, error) {
	var cart model.ShoppingCart

	db := r.db.Where("user_id = ?", userID)
	if dishID > 0 {
		db = db.Where("dish_id = ? AND dish_flavor = ?", dishID, dishFlavor)
	} else {
		db = db.Where("setmeal_id = ?", setmealID)
	}

	err := db.First(&cart).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("购物车项不存在")
		}
		return nil, err
	}

	return &cart, nil
}

func (r *ShoppingCartRepository) FindByIDAndUserID(id int64, userID int64) (*model.ShoppingCart, error) {
	var cart model.ShoppingCart

	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&cart).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("购物车项不存在")
		}
		return nil, err
	}

	return &cart, nil
}

func (r *ShoppingCartRepository) ListByUserID(userID int64) ([]model.ShoppingCart, error) {
	var carts []model.ShoppingCart

	if err := r.db.Where("user_id = ?", userID).Order("create_time ASC").Find(&carts).Error; err != nil {
		return nil, err
	}

	return carts, nil
}

func (r *ShoppingCartRepository) UpdateNumber(id int64, userID int64, number int) error {
	return r.db.Model(&model.ShoppingCart{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("number", number).Error
}

func (r *ShoppingCartRepository) IncrementNumber(id int64, userID int64, delta int) error {
	return r.db.Model(&model.ShoppingCart{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("number", gorm.Expr("number + ?", delta)).Error
}

func (r *ShoppingCartRepository) Delete(id int64, userID int64) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.ShoppingCart{}).Error
}

func (r *ShoppingCartRepository) Clean(userID int64) error {
	return r.db.Where("user_id = ?", userID).Delete(&model.ShoppingCart{}).Error
}
