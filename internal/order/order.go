// Package order 实现订单领域（含订单明细、下单、支付、状态流转、统计）。
package order

import "time"

// Order 订单模型，对应 orders 表。
type Order struct {
	ID                    int64      `gorm:"column:id" json:"id"`
	Number                string     `gorm:"column:number" json:"number"`
	Status                int        `gorm:"column:status" json:"status"`
	UserID                int64      `gorm:"column:user_id" json:"userId"`
	AddressBookID         int64      `gorm:"column:address_book_id" json:"addressBookId"`
	OrderTime             time.Time  `gorm:"column:order_time" json:"orderTime"`
	CheckoutTime          *time.Time `gorm:"column:checkout_time" json:"checkoutTime"`
	PayMethod             int        `gorm:"column:pay_method" json:"payMethod"`
	PayStatus             int        `gorm:"column:pay_status" json:"payStatus"`
	Amount                float64    `gorm:"column:amount" json:"amount"`
	Remark                string     `gorm:"column:remark" json:"remark"`
	Phone                 string     `gorm:"column:phone" json:"phone"`
	Address               string     `gorm:"column:address" json:"address"`
	Consignee             string     `gorm:"column:consignee" json:"consignee"`
	CancelReason          string     `gorm:"column:cancel_reason" json:"cancelReason"`
	RejectionReason       string     `gorm:"column:rejection_reason" json:"rejectionReason"`
	CancelTime            *time.Time `gorm:"column:cancel_time" json:"cancelTime"`
	EstimatedDeliveryTime *time.Time `gorm:"column:estimated_delivery_time" json:"estimatedDeliveryTime"`
	DeliveryStatus        int        `gorm:"column:delivery_status" json:"deliveryStatus"`
	DeliveryTime          *time.Time `gorm:"column:delivery_time" json:"deliveryTime"`
	PackAmount            float64    `gorm:"column:pack_amount" json:"packAmount"`
	TablewareNumber       int        `gorm:"column:tableware_number" json:"tablewareNumber"`
	TablewareStatus       int        `gorm:"column:tableware_status" json:"tablewareStatus"`
}

// TableName 指定表名。
func (Order) TableName() string { return "orders" }

// Detail 订单明细模型，对应 order_detail 表。
type Detail struct {
	ID         int64   `gorm:"column:id" json:"id"`
	Name       string  `gorm:"column:name" json:"name"`
	Image      string  `gorm:"column:image" json:"image"`
	OrderID    int64   `gorm:"column:order_id" json:"orderId"`
	DishID     int64   `gorm:"column:dish_id" json:"dishId"`
	SetmealID  int64   `gorm:"column:setmeal_id" json:"setmealId"`
	DishFlavor string  `gorm:"column:dish_flavor" json:"dishFlavor"`
	Number     int     `gorm:"column:number" json:"number"`
	Amount     float64 `gorm:"column:amount" json:"amount"`
}

// TableName 指定表名。
func (Detail) TableName() string { return "order_detail" }
