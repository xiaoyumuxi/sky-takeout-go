// Package report 实现数据统计与经营报表领域。
package report

// === Workspace (工作台/看板) ===

// BusinessData 今日数据概览。
type BusinessData struct {
	Turnover            float64 `json:"turnover"`
	ValidOrderCount     int64   `json:"validOrderCount"`
	OrderCompletionRate float64 `json:"orderCompletionRate"`
	UnitPrice           float64 `json:"unitPrice"`
	NewUsers            int64   `json:"newUsers"`
}

// OrderOverview 订单概览。
type OrderOverview struct {
	WaitingOrders   int64 `json:"waitingOrders"`
	DeliveredOrders int64 `json:"deliveredOrders"`
	CompletedOrders int64 `json:"completedOrders"`
	CancelledOrders int64 `json:"cancelledOrders"`
	AllOrders       int64 `json:"allOrders"`
}

// Overview 菜品/套餐启停售概览。
type Overview struct {
	Sold         int64 `json:"sold"`
	Discontinued int64 `json:"discontinued"`
}

// === Report (数据统计) ===

// TurnoverReport 营业额统计。
type TurnoverReport struct {
	DateList     string `json:"dateList"`
	TurnoverList string `json:"turnoverList"`
}

// UserReport 用户统计。
type UserReport struct {
	DateList      string `json:"dateList"`
	TotalUserList string `json:"totalUserList"`
	NewUserList   string `json:"newUserList"`
}

// OrderReport 订单统计。
type OrderReport struct {
	DateList            string  `json:"dateList"`
	OrderCountList      string  `json:"orderCountList"`
	ValidOrderCountList string  `json:"validOrderCountList"`
	TotalOrderCount     int64   `json:"totalOrderCount"`
	ValidOrderCount     int64   `json:"validOrderCount"`
	OrderCompletionRate float64 `json:"orderCompletionRate"`
}

// Top10Report 销量排名 Top10。
type Top10Report struct {
	NameList   string `json:"nameList"`
	NumberList string `json:"numberList"`
}

// === Chart (经营报表) ===

// AmountCollect 实收/未收/就餐人数。
type AmountCollect struct {
	PayTotal    float64 `json:"payTotal"`
	NoPayTotal  float64 `json:"noPayTotal"`
	TotalPerson int64   `json:"totalPerson"`
}

// HourCollect 时段/排名趋势 xaxis / series。
type HourCollect struct {
	Xaxis  []string  `json:"xaxis"`
	Series []float64 `json:"series"`
}

// PayTypeItem 支付类型或分类占比项。
type PayTypeItem struct {
	Name    string  `json:"name"`
	Percent float64 `json:"percent"`
	Value   float64 `json:"value"`
}

// Privilege 优惠指标。
type Privilege struct {
	DataList []PayTypeItem `json:"dataList"`
}
