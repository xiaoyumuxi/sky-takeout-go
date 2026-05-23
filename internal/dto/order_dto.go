package dto

type OrderSubmitDTO struct {
	AddressBookID         int64   `json:"addressBookId"`
	PayMethod             int     `json:"payMethod"`
	Remark                string  `json:"remark"`
	EstimatedDeliveryTime *string `json:"estimatedDeliveryTime"`
	DeliveryStatus        int     `json:"deliveryStatus"`
	PackAmount            float64 `json:"packAmount"`
	TablewareNumber       int     `json:"tablewareNumber"`
	TablewareStatus       int     `json:"tablewareStatus"`
}

type OrderPageQueryDTO struct {
	Page      int    `form:"page"`
	PageSize  int    `form:"pageSize"`
	Number    string `form:"number"`
	Phone     string `form:"phone"`
	Status    int    `form:"status"`
	BeginTime string `form:"beginTime"`
	EndTime   string `form:"endTime"`
}

type UserOrderPageQueryDTO struct {
	Page     int `form:"page"`
	PageSize int `form:"pageSize"`
	Status   int `form:"status"`
}

type OrderCancelDTO struct {
	ID           int64  `json:"id"`
	CancelReason string `json:"cancelReason"`
}

type OrderRejectDTO struct {
	ID              int64  `json:"id"`
	RejectionReason string `json:"rejectionReason"`
}

type OrderConfirmDTO struct {
	ID int64 `json:"id"`
}

type OrderPaymentDTO struct {
	OrderNumber string `json:"orderNumber"`
	PayMethod   int    `json:"payMethod"`
}
