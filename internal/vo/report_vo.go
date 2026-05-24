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

type OverviewVO struct {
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

// === Chart (经营报表 — 日/周/月报) ===

// AmountCollectVO 实收/未收/就餐人数
type AmountCollectVO struct {
	PayTotal    float64 `json:"payTotal"`
	NoPayTotal  float64 `json:"noPayTotal"`
	TotalPerson int64   `json:"totalPerson"`
}

// HourCollectVO 时段销售趋势 xaxis / series
type HourCollectVO struct {
	Xaxis  []string  `json:"xaxis"`
	Series []float64 `json:"series"`
}

// PayTypeItemVO 支付类型或分类占比
type PayTypeItemVO struct {
	Name    string  `json:"name"`
	Percent float64 `json:"percent"`
	Value   float64 `json:"value"`
}

// PrivilegeVO 优惠指标
type PrivilegeVO struct {
	DataList []PayTypeItemVO `json:"dataList"`
}
