// Package shop 实现店铺营业状态管理，状态保存在 Redis。
package shop

import (
	"context"
	"errors"
	"strconv"

	"github.com/redis/go-redis/v9"
)

const statusKey = "SHOP_STATUS"

// Service 管理店铺营业状态。
type Service struct {
	redis *redis.Client
}

// NewService 创建店铺 Service。
func NewService(rdb *redis.Client) *Service { return &Service{redis: rdb} }

// SetStatus 设置营业状态：0 打烊，1 营业。
func (s *Service) SetStatus(ctx context.Context, status int) error {
	if status != 0 && status != 1 {
		return errors.New("店铺状态参数非法，必须是0(打烊)或者1(营业)")
	}
	if err := s.redis.Set(ctx, statusKey, status, 0).Err(); err != nil {
		return errors.New("设置店铺状态失败")
	}
	return nil
}

// GetStatus 查询营业状态，缺省或异常时初始化为营业(1)。
func (s *Service) GetStatus(ctx context.Context) (int, error) {
	text, err := s.redis.Get(ctx, statusKey).Result()
	if err != nil {
		return s.resetToOpen(ctx)
	}

	status, err := strconv.Atoi(text)
	if err != nil || (status != 0 && status != 1) {
		return s.resetToOpen(ctx)
	}
	return status, nil
}

func (s *Service) resetToOpen(ctx context.Context) (int, error) {
	if err := s.SetStatus(ctx, 1); err != nil {
		return 0, err
	}
	return 1, nil
}
