package service

import (
	"context"
	"errors"
	"sky-takeout-go/internal/database"
	"strconv"
)

const shopStatusKey = "SHOP_STATUS"

type ShopService struct{}

func NewShopService() *ShopService {
	return &ShopService{}
}

func (s *ShopService) SetStatus(status int) error {
	if status != 0 && status != 1 {
		return errors.New("店铺状态参数非法，必须是0(打烊)或者1(营业)")
	}

	if err := database.RedisClient.Set(context.Background(), shopStatusKey, status, 0).Err(); err != nil {
		return errors.New("设置店铺状态失败")
	}

	return nil
}

func (s *ShopService) GetStatus() (int, error) {
	statusText, err := database.RedisClient.Get(context.Background(), shopStatusKey).Result()
	if err != nil {
		if err := s.SetStatus(1); err != nil {
			return 0, err
		}
		return 1, nil
	}

	status, err := strconv.Atoi(statusText)
	if err != nil || (status != 0 && status != 1) {
		if err := s.SetStatus(1); err != nil {
			return 0, err
		}
		return 1, nil
	}

	return status, nil
}
