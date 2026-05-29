package order

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"sky-takeout-go/internal/platform/web"
)

type store interface {
	CreateWithDetailsAndClearCart(ctx context.Context, o *Order, details []Detail, userID int64) error
	FindByID(ctx context.Context, id int64) (*Order, error)
	FindByNumber(ctx context.Context, number string) (*Order, error)
	FindByUserIDAndOrderID(ctx context.Context, userID, orderID int64) (*Order, error)
	FindDetailsByOrderID(ctx context.Context, orderID int64) ([]Detail, error)
	PageQuery(ctx context.Context, number, phone string, status int, beginTime, endTime string, page, pageSize int) ([]Order, int64, error)
	UserPageQuery(ctx context.Context, userID int64, status, page, pageSize int) ([]Order, int64, error)
	UpdateStatusWithTime(ctx context.Context, id int64, status int, t time.Time) error
	Confirm(ctx context.Context, id int64) error
	Reject(ctx context.Context, id int64, rejectionReason string) error
	Cancel(ctx context.Context, id int64, cancelReason string) error
	Delivery(ctx context.Context, id int64) error
	Complete(ctx context.Context, id int64) error
	CountByStatuses(ctx context.Context, statuses []int) (map[int]int64, error)
}

// CartItem 下单所需的购物车项信息。
type CartItem struct {
	Name       string
	Image      string
	DishID     int64
	SetmealID  int64
	DishFlavor string
	Number     int
	Amount     float64
}

// Address 下单所需的收货地址信息。
type Address struct {
	Phone        string
	Consignee    string
	ProvinceName string
	CityName     string
	DistrictName string
	Detail       string
}

// cartReader 读取与清理用户购物车（清理在下单事务内由 store 完成，这里仅读取）。
type cartReader interface {
	ItemsByUserID(ctx context.Context, userID int64) ([]CartItem, error)
}

// cartWriter 再来一单时把历史订单明细写回购物车。
type cartWriter interface {
	AddItem(ctx context.Context, item CartItem, userID int64) error
}

// addressReader 读取用户收货地址。
type addressReader interface {
	AddressByID(ctx context.Context, addressID, userID int64) (*Address, error)
}

// notifier 推送来单/催单提醒。
type notifier interface {
	BroadcastNewOrder(orderID int64)
	BroadcastRemind(orderID int64)
}

// Service 实现订单业务逻辑。
type Service struct {
	store     store
	carts     cartReader
	cartWrite cartWriter
	addresses addressReader
	notifier  notifier
}

// NewService 创建订单 Service。
func NewService(s store, carts cartReader, cartWrite cartWriter, addresses addressReader, n notifier) *Service {
	return &Service{store: s, carts: carts, cartWrite: cartWrite, addresses: addresses, notifier: n}
}

// Submit 用户下单：校验购物车与地址，事务化写订单并清空购物车，推送来单提醒。
func (s *Service) Submit(ctx context.Context, req SubmitRequest, userID int64) (*SubmitResponse, error) {
	items, err := s.carts.ItemsByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("查询购物车失败")
	}
	if len(items) == 0 {
		return nil, web.NewError(web.CodeCartEmpty, "购物车为空")
	}

	address, err := s.addresses.AddressByID(ctx, req.AddressBookID, userID)
	if err != nil {
		return nil, web.NewError(web.CodeAddressInvalid, "地址信息有误")
	}

	now := time.Now()
	orderNumber := generateOrderNumber()

	var totalAmount float64
	for _, item := range items {
		totalAmount += item.Amount * float64(item.Number)
	}

	o := &Order{
		Number:          orderNumber,
		Status:          1,
		UserID:          userID,
		AddressBookID:   req.AddressBookID,
		OrderTime:       now,
		PayMethod:       req.PayMethod,
		PayStatus:       0,
		Amount:          totalAmount,
		Remark:          strings.TrimSpace(req.Remark),
		Phone:           address.Phone,
		Consignee:       address.Consignee,
		Address:         buildAddressString(address),
		DeliveryStatus:  req.DeliveryStatus,
		PackAmount:      req.PackAmount,
		TablewareNumber: req.TablewareNumber,
		TablewareStatus: req.TablewareStatus,
	}

	if req.EstimatedDeliveryTime != nil && *req.EstimatedDeliveryTime != "" {
		if t, err := time.Parse("2006-01-02 15:04:05", *req.EstimatedDeliveryTime); err == nil {
			o.EstimatedDeliveryTime = &t
		}
	}

	details := make([]Detail, 0, len(items))
	for _, item := range items {
		details = append(details, Detail{
			Name:       item.Name,
			Image:      item.Image,
			DishID:     item.DishID,
			SetmealID:  item.SetmealID,
			DishFlavor: item.DishFlavor,
			Number:     item.Number,
			Amount:     item.Amount,
		})
	}

	if err := s.store.CreateWithDetailsAndClearCart(ctx, o, details, userID); err != nil {
		return nil, errors.New("下单失败")
	}

	s.notifier.BroadcastNewOrder(o.ID)

	return &SubmitResponse{
		ID:          o.ID,
		OrderAmount: totalAmount,
		OrderNumber: orderNumber,
		OrderTime:   now.Format("2006-01-02 15:04:05"),
	}, nil
}

// Payment 模拟支付：校验归属与状态后置为已付款。
func (s *Service) Payment(ctx context.Context, req PaymentRequest, userID int64) error {
	o, err := s.store.FindByNumber(ctx, req.OrderNumber)
	if err != nil {
		return err
	}
	if o.UserID != userID {
		return errors.New("无权操作此订单")
	}
	if o.Status != 1 {
		return errors.New("当前订单状态不允许支付")
	}

	if err := s.store.UpdateStatusWithTime(ctx, o.ID, 2, time.Now()); err != nil {
		return errors.New("支付失败")
	}
	return nil
}

// UserPageQuery 用户端订单分页查询。
func (s *Service) UserPageQuery(ctx context.Context, req UserPageQuery, userID int64) (*web.Page, error) {
	page, pageSize := web.NormalizePage(req.Page, req.PageSize)

	orders, total, err := s.store.UserPageQuery(ctx, userID, req.Status, page, pageSize)
	if err != nil {
		return nil, err
	}
	return web.NewPage(total, toViews(orders)), nil
}

// UserGetDetail 用户端订单详情。
func (s *Service) UserGetDetail(ctx context.Context, orderID, userID int64) (*View, error) {
	o, err := s.store.FindByUserIDAndOrderID(ctx, userID, orderID)
	if err != nil {
		return nil, err
	}
	details, err := s.store.FindDetailsByOrderID(ctx, o.ID)
	if err != nil {
		return nil, errors.New("查询订单明细失败")
	}
	view := toView(*o, details)
	return &view, nil
}

// UserCancel 用户取消订单（仅待付款/待接单可取消）。
func (s *Service) UserCancel(ctx context.Context, orderID, userID int64) error {
	o, err := s.store.FindByUserIDAndOrderID(ctx, userID, orderID)
	if err != nil {
		return err
	}
	if o.Status != 1 && o.Status != 2 {
		return errors.New("当前订单状态不允许取消")
	}
	if err := s.store.Cancel(ctx, orderID, "用户取消"); err != nil {
		return errors.New("取消失败")
	}
	return nil
}

// Remind 催单：校验订单归属后推送催单提醒。
func (s *Service) Remind(ctx context.Context, orderID, userID int64) error {
	if _, err := s.store.FindByUserIDAndOrderID(ctx, userID, orderID); err != nil {
		return err
	}
	s.notifier.BroadcastRemind(orderID)
	return nil
}

// Again 再来一单：把历史订单明细写回购物车。
func (s *Service) Again(ctx context.Context, orderID, userID int64) error {
	o, err := s.store.FindByUserIDAndOrderID(ctx, userID, orderID)
	if err != nil {
		return err
	}
	details, err := s.store.FindDetailsByOrderID(ctx, o.ID)
	if err != nil {
		return errors.New("查询订单明细失败")
	}

	for _, d := range details {
		item := CartItem{
			Name:       d.Name,
			Image:      d.Image,
			DishID:     d.DishID,
			SetmealID:  d.SetmealID,
			DishFlavor: d.DishFlavor,
			Number:     d.Number,
			Amount:     d.Amount,
		}
		if err := s.cartWrite.AddItem(ctx, item, userID); err != nil {
			return errors.New("添加购物车失败")
		}
	}
	return nil
}

// PageQuery 管理端订单分页查询。
func (s *Service) PageQuery(ctx context.Context, req PageQuery) (*web.Page, error) {
	page, pageSize := web.NormalizePage(req.Page, req.PageSize)

	orders, total, err := s.store.PageQuery(ctx,
		strings.TrimSpace(req.Number),
		strings.TrimSpace(req.Phone),
		req.Status, req.BeginTime, req.EndTime, page, pageSize)
	if err != nil {
		return nil, err
	}
	return web.NewPage(total, toViews(orders)), nil
}

// GetDetail 管理端订单详情。
func (s *Service) GetDetail(ctx context.Context, orderID int64) (*View, error) {
	o, err := s.store.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	details, err := s.store.FindDetailsByOrderID(ctx, o.ID)
	if err != nil {
		return nil, errors.New("查询订单明细失败")
	}
	view := toView(*o, details)
	return &view, nil
}

// Confirm 接单。
func (s *Service) Confirm(ctx context.Context, id int64) error {
	if _, err := s.store.FindByID(ctx, id); err != nil {
		return err
	}
	if err := s.store.Confirm(ctx, id); err != nil {
		return errors.New("接单失败")
	}
	return nil
}

// Reject 拒单（仅待接单可拒）。
func (s *Service) Reject(ctx context.Context, id int64, rejectionReason string) error {
	o, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if o.Status != 2 {
		return errors.New("当前订单状态不允许拒单")
	}
	if err := s.store.Reject(ctx, id, rejectionReason); err != nil {
		return errors.New("拒单失败")
	}
	return nil
}

// Cancel 管理端取消订单。
func (s *Service) Cancel(ctx context.Context, id int64, cancelReason string) error {
	if _, err := s.store.FindByID(ctx, id); err != nil {
		return err
	}
	if err := s.store.Cancel(ctx, id, cancelReason); err != nil {
		return errors.New("取消订单失败")
	}
	return nil
}

// Delivery 派送（仅已接单可派送）。
func (s *Service) Delivery(ctx context.Context, id int64) error {
	o, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if o.Status != 3 {
		return errors.New("当前订单状态不允许派送")
	}
	if err := s.store.Delivery(ctx, id); err != nil {
		return errors.New("派送失败")
	}
	return nil
}

// Complete 完成订单（仅派送中可完成）。
func (s *Service) Complete(ctx context.Context, id int64) error {
	o, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if o.Status != 4 {
		return errors.New("当前订单状态不允许完成")
	}
	if err := s.store.Complete(ctx, id); err != nil {
		return errors.New("完成订单失败")
	}
	return nil
}

// Statistics 统计待接单、待派送、派送中数量。
func (s *Service) Statistics(ctx context.Context) (*StatisticsResponse, error) {
	counts, err := s.store.CountByStatuses(ctx, []int{2, 3, 4})
	if err != nil {
		return nil, errors.New("查询订单统计失败")
	}
	return &StatisticsResponse{
		ToBeConfirmed:      counts[2],
		Confirmed:          counts[3],
		DeliveryInProgress: counts[4],
	}, nil
}

// generateOrderNumber 生成订单号：时间戳 + 6 位随机数。
// math/rand/v2 已自动播种，无需手动 Seed。
func generateOrderNumber() string {
	return fmt.Sprintf("%s%06d", time.Now().Format("20060102150405"), rand.IntN(1000000))
}

func buildAddressString(a *Address) string {
	parts := make([]string, 0, 4)
	for _, p := range []string{a.ProvinceName, a.CityName, a.DistrictName, a.Detail} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, " ")
}
