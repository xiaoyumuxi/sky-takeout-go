package order

import "time"

// SubmitRequest 用户下单请求。
type SubmitRequest struct {
	AddressBookID         int64   `json:"addressBookId" form:"addressBookId"`
	PayMethod             int     `json:"payMethod" form:"payMethod"`
	Remark                string  `json:"remark" form:"remark"`
	EstimatedDeliveryTime *string `json:"estimatedDeliveryTime" form:"estimatedDeliveryTime"`
	DeliveryStatus        int     `json:"deliveryStatus" form:"deliveryStatus"`
	PackAmount            float64 `json:"packAmount" form:"packAmount"`
	TablewareNumber       int     `json:"tablewareNumber" form:"tablewareNumber"`
	TablewareStatus       int     `json:"tablewareStatus" form:"tablewareStatus"`
}

// PageQuery 管理端订单分页查询参数。
type PageQuery struct {
	Page      int    `form:"page"`
	PageSize  int    `form:"pageSize"`
	Number    string `form:"number"`
	Phone     string `form:"phone"`
	Status    int    `form:"status"`
	BeginTime string `form:"beginTime"`
	EndTime   string `form:"endTime"`
}

// UserPageQuery 用户端订单分页查询参数。
type UserPageQuery struct {
	Page     int `form:"page"`
	PageSize int `form:"pageSize"`
	Status   int `form:"status"`
}

// CancelRequest 取消订单请求。
type CancelRequest struct {
	ID           int64  `json:"id"`
	CancelReason string `json:"cancelReason"`
}

// RejectRequest 拒单请求。
type RejectRequest struct {
	ID              int64  `json:"id"`
	RejectionReason string `json:"rejectionReason"`
}

// ConfirmRequest 接单请求。
type ConfirmRequest struct {
	ID int64 `json:"id"`
}

// IDRequest 仅含订单 ID 的请求（催单/再来一单）。
type IDRequest struct {
	ID int64 `json:"id"`
}

// PaymentRequest 支付请求。
type PaymentRequest struct {
	OrderNumber string `json:"orderNumber" form:"orderNumber"`
	PayMethod   int    `json:"payMethod" form:"payMethod"`
}

// SubmitResponse 下单响应。
type SubmitResponse struct {
	ID          int64   `json:"id"`
	OrderAmount float64 `json:"orderAmount"`
	OrderNumber string  `json:"orderNumber"`
	OrderTime   string  `json:"orderTime"`
}

// StatisticsResponse 各状态订单数量统计。
type StatisticsResponse struct {
	ToBeConfirmed      int64 `json:"toBeConfirmed"`
	Confirmed          int64 `json:"confirmed"`
	DeliveryInProgress int64 `json:"deliveryInProgress"`
}

// DetailView 订单明细视图。
type DetailView struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Image      string  `json:"image"`
	OrderID    int64   `json:"orderId"`
	DishID     int64   `json:"dishId"`
	SetmealID  int64   `json:"setmealId"`
	DishFlavor string  `json:"dishFlavor"`
	Number     int     `json:"number"`
	Amount     float64 `json:"amount"`
}

// View 订单视图。
type View struct {
	ID                    int64        `json:"id"`
	Number                string       `json:"number"`
	Status                int          `json:"status"`
	UserID                int64        `json:"userId"`
	AddressBookID         int64        `json:"addressBookId"`
	OrderTime             time.Time    `json:"orderTime"`
	CheckoutTime          *time.Time   `json:"checkoutTime"`
	PayMethod             int          `json:"payMethod"`
	PayStatus             int          `json:"payStatus"`
	Amount                float64      `json:"amount"`
	Remark                string       `json:"remark"`
	Phone                 string       `json:"phone"`
	Address               string       `json:"address"`
	Consignee             string       `json:"consignee"`
	CancelReason          string       `json:"cancelReason"`
	RejectionReason       string       `json:"rejectionReason"`
	CancelTime            *time.Time   `json:"cancelTime"`
	EstimatedDeliveryTime *time.Time   `json:"estimatedDeliveryTime"`
	DeliveryStatus        int          `json:"deliveryStatus"`
	DeliveryTime          *time.Time   `json:"deliveryTime"`
	PackAmount            float64      `json:"packAmount"`
	TablewareNumber       int          `json:"tablewareNumber"`
	TablewareStatus       int          `json:"tablewareStatus"`
	OrderDetailList       []DetailView `json:"orderDetailList,omitempty"`
}

func toView(o Order, details []Detail) View {
	detailViews := make([]DetailView, 0, len(details))
	for _, d := range details {
		detailViews = append(detailViews, DetailView{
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

	return View{
		ID:                    o.ID,
		Number:                o.Number,
		Status:                o.Status,
		UserID:                o.UserID,
		AddressBookID:         o.AddressBookID,
		OrderTime:             o.OrderTime,
		CheckoutTime:          o.CheckoutTime,
		PayMethod:             o.PayMethod,
		PayStatus:             o.PayStatus,
		Amount:                o.Amount,
		Remark:                o.Remark,
		Phone:                 o.Phone,
		Address:               o.Address,
		Consignee:             o.Consignee,
		CancelReason:          o.CancelReason,
		RejectionReason:       o.RejectionReason,
		CancelTime:            o.CancelTime,
		EstimatedDeliveryTime: o.EstimatedDeliveryTime,
		DeliveryStatus:        o.DeliveryStatus,
		DeliveryTime:          o.DeliveryTime,
		PackAmount:            o.PackAmount,
		TablewareNumber:       o.TablewareNumber,
		TablewareStatus:       o.TablewareStatus,
		OrderDetailList:       detailViews,
	}
}

func toViews(orders []Order) []View {
	views := make([]View, 0, len(orders))
	for _, o := range orders {
		views = append(views, toView(o, nil))
	}
	return views
}
