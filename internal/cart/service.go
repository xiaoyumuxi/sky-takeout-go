package cart

import (
	"context"
	"errors"
	"strings"
	"time"
)

type store interface {
	Create(ctx context.Context, item *Item) error
	FindMatched(ctx context.Context, userID, dishID, setmealID int64, dishFlavor string) (*Item, error)
	FindByIDAndUserID(ctx context.Context, id, userID int64) (*Item, error)
	ListByUserID(ctx context.Context, userID int64) ([]Item, error)
	UpdateNumber(ctx context.Context, id, userID int64, number int) error
	IncrementNumber(ctx context.Context, id, userID int64, delta int) error
	Delete(ctx context.Context, id, userID int64) error
	Clean(ctx context.Context, userID int64) error
}

// ProductInfo 加入购物车所需的商品信息。
type ProductInfo struct {
	Name   string
	Image  string
	Price  float64
	Status int
}

// dishLookup 按 ID 查询菜品信息。
type dishLookup interface {
	ProductInfo(ctx context.Context, id int64) (*ProductInfo, error)
}

// setmealLookup 按 ID 查询套餐信息。
type setmealLookup interface {
	ProductInfo(ctx context.Context, id int64) (*ProductInfo, error)
}

// Service 实现购物车业务逻辑。
type Service struct {
	store    store
	dishes   dishLookup
	setmeals setmealLookup
}

// NewService 创建购物车 Service。
func NewService(s store, dishes dishLookup, setmeals setmealLookup) *Service {
	return &Service{store: s, dishes: dishes, setmeals: setmeals}
}

// Add 加入购物车：已存在则数量 +1，否则新建。
func (s *Service) Add(ctx context.Context, req Request, userID int64) error {
	dishID, setmealID, dishFlavor, err := parseTarget(req)
	if err != nil {
		return err
	}

	item, err := s.store.FindMatched(ctx, userID, dishID, setmealID, dishFlavor)
	if err == nil {
		return s.store.IncrementNumber(ctx, item.ID, userID, 1)
	}
	if !errors.Is(err, ErrItemNotFound) {
		return errors.New("查询购物车失败")
	}

	item, err = s.buildItem(ctx, userID, dishID, setmealID, dishFlavor)
	if err != nil {
		return err
	}
	if err := s.store.Create(ctx, item); err != nil {
		return errors.New("添加购物车失败")
	}
	return nil
}

// List 查询用户购物车。
func (s *Service) List(ctx context.Context, userID int64) ([]Item, error) {
	return s.store.ListByUserID(ctx, userID)
}

// Clean 清空用户购物车。
func (s *Service) Clean(ctx context.Context, userID int64) error {
	if err := s.store.Clean(ctx, userID); err != nil {
		return errors.New("清空购物车失败")
	}
	return nil
}

// Sub 购物车数量 -1，减到 0 则删除该项。
func (s *Service) Sub(ctx context.Context, req Request, userID int64) error {
	dishID, setmealID, dishFlavor, err := parseTarget(req)
	if err != nil {
		return err
	}

	item, err := s.store.FindMatched(ctx, userID, dishID, setmealID, dishFlavor)
	if err != nil {
		return err
	}

	if item.Number <= 1 {
		return s.store.Delete(ctx, item.ID, userID)
	}
	if err := s.store.IncrementNumber(ctx, item.ID, userID, -1); err != nil {
		return errors.New("减少购物车数量失败")
	}
	return nil
}

// Delete 删除购物车单项。
func (s *Service) Delete(ctx context.Context, id, userID int64) error {
	if _, err := s.store.FindByIDAndUserID(ctx, id, userID); err != nil {
		return err
	}
	if err := s.store.Delete(ctx, id, userID); err != nil {
		return errors.New("删除购物车项失败")
	}
	return nil
}

// UpdateNumber 修改购物车数量。
func (s *Service) UpdateNumber(ctx context.Context, req Request, userID int64) error {
	if req.ID <= 0 {
		return errors.New("购物车ID错误")
	}
	number := req.Number.Int()
	if number <= 0 {
		return errors.New("购物车数量必须大于0")
	}
	if _, err := s.store.FindByIDAndUserID(ctx, req.ID, userID); err != nil {
		return err
	}
	if err := s.store.UpdateNumber(ctx, req.ID, userID, number); err != nil {
		return errors.New("修改购物车数量失败")
	}
	return nil
}

func (s *Service) buildItem(ctx context.Context, userID, dishID, setmealID int64, dishFlavor string) (*Item, error) {
	if dishID > 0 {
		info, err := s.dishes.ProductInfo(ctx, dishID)
		if err != nil {
			return nil, err
		}
		if info.Status != 1 {
			return nil, errors.New("菜品已停售")
		}
		return &Item{
			Name:       info.Name,
			Image:      info.Image,
			UserID:     userID,
			DishID:     dishID,
			DishFlavor: dishFlavor,
			Number:     1,
			Amount:     info.Price,
			CreateTime: time.Now(),
		}, nil
	}

	info, err := s.setmeals.ProductInfo(ctx, setmealID)
	if err != nil {
		return nil, err
	}
	if info.Status != 1 {
		return nil, errors.New("套餐已停售")
	}
	return &Item{
		Name:       info.Name,
		Image:      info.Image,
		UserID:     userID,
		SetmealID:  setmealID,
		Number:     1,
		Amount:     info.Price,
		CreateTime: time.Now(),
	}, nil
}

func parseTarget(req Request) (dishID, setmealID int64, dishFlavor string, err error) {
	dishID = req.DishID.Int64()
	setmealID = req.SetmealID.Int64()

	if dishID <= 0 && setmealID <= 0 {
		return 0, 0, "", errors.New("菜品或套餐不能为空")
	}
	if dishID > 0 && setmealID > 0 {
		return 0, 0, "", errors.New("菜品和套餐不能同时添加")
	}
	return dishID, setmealID, strings.TrimSpace(req.DishFlavor), nil
}
