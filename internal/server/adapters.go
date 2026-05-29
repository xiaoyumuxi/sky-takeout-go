package server

import (
	"context"
	"time"

	"sky-takeout-go/internal/cart"
	"sky-takeout-go/internal/dish"
	"sky-takeout-go/internal/order"
	"sky-takeout-go/internal/setmeal"
	"sky-takeout-go/internal/user"
)

// 本文件集中放置跨领域的适配器：把一个领域的 Store 适配成另一个领域 Service
// 所需的消费方接口。适配器只做字段搬运，不含业务逻辑。

// dishCategoryAdapter 让 setmeal 通过 dish.Store 查询菜品信息。
type dishInfoAdapter struct {
	store *dish.Store
}

func (a dishInfoAdapter) FindInfoByIDs(ctx context.Context, ids []int64) ([]setmeal.DishInfo, error) {
	dishes, err := a.store.FindByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	infos := make([]setmeal.DishInfo, 0, len(dishes))
	for _, d := range dishes {
		infos = append(infos, setmeal.DishInfo{ID: d.ID, Name: d.Name, Price: d.Price, Status: d.Status})
	}
	return infos, nil
}

// dishCartAdapter 让 cart 通过 dish.Store 查询单个菜品信息。
type dishCartAdapter struct {
	store *dish.Store
}

func (a dishCartAdapter) ProductInfo(ctx context.Context, id int64) (*cart.ProductInfo, error) {
	d, err := a.store.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &cart.ProductInfo{Name: d.Name, Image: d.Pic, Price: d.Price, Status: d.Status}, nil
}

// setmealCartAdapter 让 cart 通过 setmeal.Store 查询单个套餐信息。
type setmealCartAdapter struct {
	store *setmeal.Store
}

func (a setmealCartAdapter) ProductInfo(ctx context.Context, id int64) (*cart.ProductInfo, error) {
	m, err := a.store.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &cart.ProductInfo{Name: m.Name, Image: m.Pic, Price: m.Price, Status: m.Status}, nil
}

// cartOrderAdapter 让 order 读取购物车项（下单时）。
type cartOrderAdapter struct {
	store *cart.Store
}

func (a cartOrderAdapter) ItemsByUserID(ctx context.Context, userID int64) ([]order.CartItem, error) {
	items, err := a.store.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	result := make([]order.CartItem, 0, len(items))
	for _, it := range items {
		result = append(result, order.CartItem{
			Name:       it.Name,
			Image:      it.Image,
			DishID:     it.DishID,
			SetmealID:  it.SetmealID,
			DishFlavor: it.DishFlavor,
			Number:     it.Number,
			Amount:     it.Amount,
		})
	}
	return result, nil
}

// cartWriterAdapter 让 order 在「再来一单」时把明细写回购物车。
type cartWriterAdapter struct {
	store *cart.Store
}

func (a cartWriterAdapter) AddItem(ctx context.Context, item order.CartItem, userID int64) error {
	return a.store.Create(ctx, &cart.Item{
		Name:       item.Name,
		Image:      item.Image,
		UserID:     userID,
		DishID:     item.DishID,
		SetmealID:  item.SetmealID,
		DishFlavor: item.DishFlavor,
		Number:     item.Number,
		Amount:     item.Amount,
		CreateTime: time.Now(),
	})
}

// addressOrderAdapter 让 order 读取用户收货地址。
type addressOrderAdapter struct {
	store *user.Store
}

func (a addressOrderAdapter) AddressByID(ctx context.Context, addressID, userID int64) (*order.Address, error) {
	addr, err := a.store.FindAddressByIDAndUserID(ctx, addressID, userID)
	if err != nil {
		return nil, err
	}
	return &order.Address{
		Phone:        addr.Phone,
		Consignee:    addr.Consignee,
		ProvinceName: addr.ProvinceName,
		CityName:     addr.CityName,
		DistrictName: addr.DistrictName,
		Detail:       addr.Detail,
	}, nil
}
