package vo

import "time"

type OrderStatisticsVO struct {
	ToBeConfirmed      int64 `json:"toBeConfirmed"`
	Confirmed          int64 `json:"confirmed"`
	DeliveryInProgress int64 `json:"deliveryInProgress"`
}

type OrderDetailVO struct {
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

type OrderVO struct {
	ID                    int64           `json:"id"`
	Number                string          `json:"number"`
	Status                int             `json:"status"`
	UserID                int64           `json:"userId"`
	AddressBookID         int64           `json:"addressBookId"`
	OrderTime             time.Time       `json:"orderTime"`
	CheckoutTime          *time.Time      `json:"checkoutTime"`
	PayMethod             int             `json:"payMethod"`
	PayStatus             int             `json:"payStatus"`
	Amount                float64         `json:"amount"`
	Remark                string          `json:"remark"`
	Phone                 string          `json:"phone"`
	Address               string          `json:"address"`
	Consignee             string          `json:"consignee"`
	CancelReason          string          `json:"cancelReason"`
	RejectionReason       string          `json:"rejectionReason"`
	CancelTime            *time.Time      `json:"cancelTime"`
	EstimatedDeliveryTime *time.Time      `json:"estimatedDeliveryTime"`
	DeliveryStatus        int             `json:"deliveryStatus"`
	DeliveryTime          *time.Time      `json:"deliveryTime"`
	PackAmount            float64         `json:"packAmount"`
	TablewareNumber       int             `json:"tablewareNumber"`
	TablewareStatus       int             `json:"tablewareStatus"`
	OrderDetailList       []OrderDetailVO `json:"orderDetailList,omitempty"`
}

type OrderSubmitVO struct {
	ID          int64   `json:"id"`
	OrderAmount float64 `json:"orderAmount"`
	OrderNumber string  `json:"orderNumber"`
	OrderTime   string  `json:"orderTime"`
}
