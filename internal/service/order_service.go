package service

import (
	"errors"
	"fmt"
	"math/rand"
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/model"
	"sky-takeout-go/internal/repository"
	"sky-takeout-go/internal/utils/errorcode"
	"sky-takeout-go/internal/vo"
	"sky-takeout-go/internal/ws"
	"strings"
	"time"
)

type OrderService struct {
	orderRepository        *repository.OrderRepository
	shoppingCartRepository *repository.ShoppingCartRepository
	addressBookRepository  *repository.AddressBookRepository
	dishRepository         *repository.DishRepository
	setmealRepository      *repository.SetmealRepository
	hub                    *ws.Hub
}

func NewOrderService(
	orderRepository *repository.OrderRepository,
	shoppingCartRepository *repository.ShoppingCartRepository,
	addressBookRepository *repository.AddressBookRepository,
	dishRepository *repository.DishRepository,
	setmealRepository *repository.SetmealRepository,
	hub *ws.Hub,
) *OrderService {
	return &OrderService{
		orderRepository:        orderRepository,
		shoppingCartRepository: shoppingCartRepository,
		addressBookRepository:  addressBookRepository,
		dishRepository:         dishRepository,
		setmealRepository:      setmealRepository,
		hub:                    hub,
	}
}

func (s *OrderService) Submit(req dto.OrderSubmitDTO, userID int64) (*vo.OrderSubmitVO, error) {
	carts, err := s.shoppingCartRepository.ListByUserID(userID)
	if err != nil {
		return nil, errors.New("查询购物车失败")
	}
	if len(carts) == 0 {
		return nil, errorcode.ErrCartEmpty
	}

	address, err := s.addressBookRepository.FindByIDAndUserID(req.AddressBookID, userID)
	if err != nil {
		return nil, errorcode.ErrAddressInvalid
	}

	now := time.Now()
	orderNumber := generateOrderNumber()

	var totalAmount float64
	for _, cart := range carts {
		totalAmount += cart.Amount * float64(cart.Number)
	}

	order := &model.Orders{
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
		t, err := time.Parse("2006-01-02 15:04:05", *req.EstimatedDeliveryTime)
		if err == nil {
			order.EstimatedDeliveryTime = &t
		}
	}

	if err := s.orderRepository.Save(order); err != nil {
		return nil, errors.New("下单失败")
	}

	details := make([]model.OrderDetail, 0, len(carts))
	for _, cart := range carts {
		details = append(details, model.OrderDetail{
			Name:       cart.Name,
			Image:      cart.Image,
			OrderID:    order.ID,
			DishID:     cart.DishID,
			SetmealID:  cart.SetmealID,
			DishFlavor: cart.DishFlavor,
			Number:     cart.Number,
			Amount:     cart.Amount,
		})
	}

	if err := s.orderRepository.SaveOrderDetails(details); err != nil {
		return nil, errors.New("保存订单明细失败")
	}

	if err := s.shoppingCartRepository.Clean(userID); err != nil {
		return nil, errors.New("清空购物车失败")
	}

	// 下单成功，推送 WebSocket 新订单提醒
	s.hub.BroadcastNewOrder(order.ID)

	return &vo.OrderSubmitVO{
		ID:          order.ID,
		OrderAmount: totalAmount,
		OrderNumber: orderNumber,
		OrderTime:   now.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *OrderService) Payment(req dto.OrderPaymentDTO, userID int64) error {
	order, err := s.orderRepository.FindByNumber(req.OrderNumber)
	if err != nil {
		return err
	}
	if order.UserID != userID {
		return errors.New("无权操作此订单")
	}
	if order.Status != 1 {
		return errors.New("当前订单状态不允许支付")
	}

	now := time.Now()
	if err := s.orderRepository.UpdateStatusWithTime(order.ID, 2, now); err != nil {
		return errors.New("支付失败")
	}

	return nil
}

func (s *OrderService) UserPageQuery(req dto.UserOrderPageQueryDTO, userID int64) (*vo.PageResult, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	orders, total, err := s.orderRepository.UserPageQuery(userID, req.Status, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	orderVOs := make([]vo.OrderVO, 0, len(orders))
	for _, order := range orders {
		orderVOs = append(orderVOs, orderToVO(order, nil))
	}

	return &vo.PageResult{
		Total:   total,
		Records: orderVOs,
	}, nil
}

func (s *OrderService) UserGetDetail(orderID, userID int64) (*vo.OrderVO, error) {
	order, err := s.orderRepository.FindByUserIDAndOrderID(userID, orderID)
	if err != nil {
		return nil, err
	}

	details, err := s.orderRepository.FindDetailByOrderID(order.ID)
	if err != nil {
		return nil, errors.New("查询订单明细失败")
	}

	result := orderToVO(*order, details)
	return &result, nil
}

func (s *OrderService) UserCancel(orderID int64, userID int64) error {
	order, err := s.orderRepository.FindByUserIDAndOrderID(userID, orderID)
	if err != nil {
		return err
	}

	if order.Status != 1 && order.Status != 2 {
		return errors.New("当前订单状态不允许取消")
	}

	if err := s.orderRepository.CancelOrder(orderID, "用户取消"); err != nil {
		return errors.New("取消失败")
	}

	return nil
}

func (s *OrderService) Remind(orderID int64, userID int64) error {
	if _, err := s.orderRepository.FindByUserIDAndOrderID(userID, orderID); err != nil {
		return err
	}

	// 催单成功，推送 WebSocket 催单提醒
	s.hub.BroadcastRemind(orderID)

	return nil
}

func (s *OrderService) Again(orderID int64, userID int64) error {
	order, err := s.orderRepository.FindByUserIDAndOrderID(userID, orderID)
	if err != nil {
		return err
	}

	details, err := s.orderRepository.FindDetailByOrderID(order.ID)
	if err != nil {
		return errors.New("查询订单明细失败")
	}

	now := time.Now()
	for _, detail := range details {
		cart := &model.ShoppingCart{
			Name:       detail.Name,
			Image:      detail.Image,
			UserID:     userID,
			DishID:     detail.DishID,
			SetmealID:  detail.SetmealID,
			DishFlavor: detail.DishFlavor,
			Number:     detail.Number,
			Amount:     detail.Amount,
			CreateTime: now,
		}

		if err := s.shoppingCartRepository.Save(cart); err != nil {
			return errors.New("添加购物车失败")
		}
	}

	return nil
}

func (s *OrderService) PageQuery(req dto.OrderPageQueryDTO) (*vo.PageResult, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	orders, total, err := s.orderRepository.PageQuery(
		strings.TrimSpace(req.Number),
		strings.TrimSpace(req.Phone),
		req.Status,
		req.BeginTime,
		req.EndTime,
		req.Page,
		req.PageSize,
	)
	if err != nil {
		return nil, err
	}

	orderVOs := make([]vo.OrderVO, 0, len(orders))
	for _, order := range orders {
		orderVOs = append(orderVOs, orderToVO(order, nil))
	}

	return &vo.PageResult{
		Total:   total,
		Records: orderVOs,
	}, nil
}

func (s *OrderService) GetDetail(orderID int64) (*vo.OrderVO, error) {
	order, err := s.orderRepository.FindByID(orderID)
	if err != nil {
		return nil, err
	}

	details, err := s.orderRepository.FindDetailByOrderID(order.ID)
	if err != nil {
		return nil, errors.New("查询订单明细失败")
	}

	result := orderToVO(*order, details)
	return &result, nil
}

func (s *OrderService) Confirm(id int64) error {
	if _, err := s.orderRepository.FindByID(id); err != nil {
		return err
	}

	if err := s.orderRepository.ConfirmOrder(id); err != nil {
		return errors.New("接单失败")
	}

	return nil
}

func (s *OrderService) Reject(id int64, rejectionReason string) error {
	order, err := s.orderRepository.FindByID(id)
	if err != nil {
		return err
	}
	if order.Status != 2 {
		return errors.New("当前订单状态不允许拒单")
	}

	if err := s.orderRepository.RejectOrder(id, rejectionReason); err != nil {
		return errors.New("拒单失败")
	}

	return nil
}

func (s *OrderService) Cancel(id int64, cancelReason string) error {
	if _, err := s.orderRepository.FindByID(id); err != nil {
		return err
	}

	if err := s.orderRepository.CancelOrder(id, cancelReason); err != nil {
		return errors.New("取消订单失败")
	}

	return nil
}

func (s *OrderService) Delivery(id int64) error {
	order, err := s.orderRepository.FindByID(id)
	if err != nil {
		return err
	}
	if order.Status != 3 {
		return errors.New("当前订单状态不允许派送")
	}

	if err := s.orderRepository.DeliveryOrder(id); err != nil {
		return errors.New("派送失败")
	}

	return nil
}

func (s *OrderService) Complete(id int64) error {
	order, err := s.orderRepository.FindByID(id)
	if err != nil {
		return err
	}
	if order.Status != 4 {
		return errors.New("当前订单状态不允许完成")
	}

	if err := s.orderRepository.CompleteOrder(id); err != nil {
		return errors.New("完成订单失败")
	}

	return nil
}

func (s *OrderService) Statistics() (*vo.OrderStatisticsVO, error) {
	statuses := []int{2, 3, 4}
	counts, err := s.orderRepository.CountByStatuses(statuses)
	if err != nil {
		return nil, errors.New("查询订单统计失败")
	}

	return &vo.OrderStatisticsVO{
		ToBeConfirmed:      counts[2],
		Confirmed:          counts[3],
		DeliveryInProgress: counts[4],
	}, nil
}

func generateOrderNumber() string {
	now := time.Now()
	rand.Seed(time.Now().UnixNano())
	randomDigits := rand.Intn(1000000)
	return fmt.Sprintf("%s%06d", now.Format("20060102150405"), randomDigits)
}

func buildAddressString(address *model.AddressBook) string {
	parts := make([]string, 0, 5)
	if address.ProvinceName != "" {
		parts = append(parts, address.ProvinceName)
	}
	if address.CityName != "" {
		parts = append(parts, address.CityName)
	}
	if address.DistrictName != "" {
		parts = append(parts, address.DistrictName)
	}
	if address.Detail != "" {
		parts = append(parts, address.Detail)
	}
	return strings.Join(parts, " ")
}

func orderToVO(order model.Orders, details []model.OrderDetail) vo.OrderVO {
	detailVOs := make([]vo.OrderDetailVO, 0, len(details))
	for _, d := range details {
		detailVOs = append(detailVOs, vo.OrderDetailVO{
			ID:         d.ID,
			Name:       d.Name,
			Image:      d.Image,
			OrderID:    d.OrderID,
			DishID:     d.DishID,
			SetmealID:  d.SetmealID,
			DishFlavor: d.DishFlavor,
			Number:     d.Number,
			Amount:     d.Amount,
		})
	}

	return vo.OrderVO{
		ID:                    order.ID,
		Number:                order.Number,
		Status:                order.Status,
		UserID:                order.UserID,
		AddressBookID:         order.AddressBookID,
		OrderTime:             order.OrderTime,
		CheckoutTime:          order.CheckoutTime,
		PayMethod:             order.PayMethod,
		PayStatus:             order.PayStatus,
		Amount:                order.Amount,
		Remark:                order.Remark,
		Phone:                 order.Phone,
		Address:               order.Address,
		Consignee:             order.Consignee,
		CancelReason:          order.CancelReason,
		RejectionReason:       order.RejectionReason,
		CancelTime:            order.CancelTime,
		EstimatedDeliveryTime: order.EstimatedDeliveryTime,
		DeliveryStatus:        order.DeliveryStatus,
		DeliveryTime:          order.DeliveryTime,
		PackAmount:            order.PackAmount,
		TablewareNumber:       order.TablewareNumber,
		TablewareStatus:       order.TablewareStatus,
		OrderDetailList:       detailVOs,
	}
}
