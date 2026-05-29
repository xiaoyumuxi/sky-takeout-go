package category

import (
	"context"
	"errors"
)

// Checker 提供给其他领域（菜品/套餐）的分类校验能力，包装 Store。
type Checker struct {
	store *Store
}

// NewChecker 创建分类校验器。
func NewChecker(store *Store) *Checker { return &Checker{store: store} }

// IsDishCategory 校验分类存在且为菜品分类（type=1）。
func (c *Checker) IsDishCategory(ctx context.Context, categoryID int64) error {
	cat, err := c.store.FindByID(ctx, categoryID)
	if err != nil {
		return err
	}
	if cat.Type != 1 {
		return errors.New("菜品只能选择菜品分类")
	}
	return nil
}

// IsSetmealCategory 校验分类存在且为套餐分类（type=2）。
func (c *Checker) IsSetmealCategory(ctx context.Context, categoryID int64) error {
	cat, err := c.store.FindByID(ctx, categoryID)
	if err != nil {
		return err
	}
	if cat.Type != 2 {
		return errors.New("套餐只能选择套餐分类")
	}
	return nil
}
