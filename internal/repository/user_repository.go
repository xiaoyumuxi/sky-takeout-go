package repository

import (
	"errors"
	"sky-takeout-go/internal/model"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) FindByOpenID(openID string) (*model.User, error) {
	var user model.User

	err := r.db.Where("openid = ?", openID).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) Save(user *model.User) error {
	return r.db.Create(user).Error
}
