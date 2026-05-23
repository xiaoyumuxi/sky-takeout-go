package model

import "time"

type Orders struct {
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

func (Orders) TableName() string {
	return "orders"
}
