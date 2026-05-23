package vo

// === Workspace (工作台/看板) ===

type BusinessDataVO struct {
	Turnover            float64 `json:"turnover"`
	ValidOrderCount     int64   `json:"validOrderCount"`
	OrderCompletionRate float64 `json:"orderCompletionRate"`
	UnitPrice           float64 `json:"unitPrice"`
	NewUsers            int64   `json:"newUsers"`
}

type OrderOverviewVO struct {
	WaitingOrders   int64 `json:"waitingOrders"`
	DeliveredOrders int64 `json:"deliveredOrders"`
	CompletedOrders int64 `json:"completedOrders"`
	CancelledOrders int64 `json:"cancelledOrders"`
	AllOrders       int64 `json:"allOrders"`
}

type DishOverviewVO struct {
	Sold         int64 `json:"sold"`
	Discontinued int64 `json:"discontinued"`
}

// === Report (数据统计) ===

type TurnoverReportVO struct {
	DateList     string `json:"dateList"`
	TurnoverList string `json:"turnoverList"`
}

type UserReportVO struct {
	DateList      string `json:"dateList"`
	TotalUserList string `json:"totalUserList"`
	NewUserList   string `json:"newUserList"`
}

type OrderReportVO struct {
	DateList            string  `json:"dateList"`
	OrderCountList      string  `json:"orderCountList"`
	ValidOrderCountList string  `json:"validOrderCountList"`
	TotalOrderCount     int64   `json:"totalOrderCount"`
	ValidOrderCount     int64   `json:"validOrderCount"`
	OrderCompletionRate float64 `json:"orderCompletionRate"`
}

type Top10ReportVO struct {
	NameList   string `json:"nameList"`
	NumberList string `json:"numberList"`
}
