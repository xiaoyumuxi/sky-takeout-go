package report

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type store interface {
	TodayTurnover(ctx context.Context) (float64, error)
	TodayValidOrderCount(ctx context.Context) (int64, error)
	TodayTotalOrderCount(ctx context.Context) (int64, error)
	TodayNewUsers(ctx context.Context) (int64, error)
	CountOrdersByStatus(ctx context.Context, status int) (int64, error)
	CountAllOrders(ctx context.Context) (int64, error)
	CountDishByStatus(ctx context.Context, status int) (int64, error)
	CountSetmealByStatus(ctx context.Context, status int) (int64, error)
	TurnoverByDateRange(ctx context.Context, begin, end string) (map[string]float64, error)
	NewUserCountByDateRange(ctx context.Context, begin, end string) (map[string]int64, error)
	TotalUserCountBefore(ctx context.Context, date string) (int64, error)
	OrderCountByDateRange(ctx context.Context, begin, end string) (map[string]int64, error)
	ValidOrderCountByDateRange(ctx context.Context, begin, end string) (map[string]int64, error)
	Top10ByDateRange(ctx context.Context, begin, end string) ([]SalesRanking, error)
	HourlyAmountByDate(ctx context.Context, date string) ([]HourAmount, error)
	HourlyCountByDate(ctx context.Context, date string) ([]HourCount, error)
	PayMethodStatsByDate(ctx context.Context, date string) ([]PayMethodAmount, error)
	PayMethodStatsByDateRange(ctx context.Context, begin, end string) ([]PayMethodAmount, error)
	PaidAmountByDate(ctx context.Context, date string) (float64, error)
	UnpaidAmountByDate(ctx context.Context, date string) (float64, error)
	PersonCountByDate(ctx context.Context, date string) (int64, error)
	CategorySalesByDate(ctx context.Context, date string) ([]CategorySales, error)
	CategorySalesByDateRange(ctx context.Context, begin, end string) ([]CategorySales, error)
	DishRankingByDate(ctx context.Context, date string) ([]DishSalesRanking, error)
	DishRankingByDateRange(ctx context.Context, begin, end string) ([]DishSalesRanking, error)
}

// Service 实现数据统计与报表业务逻辑。
type Service struct {
	store store
}

// NewService 创建报表 Service。
func NewService(s store) *Service { return &Service{store: s} }

// === Workspace ===

func (s *Service) BusinessData(ctx context.Context) (*BusinessData, error) {
	turnover, err := s.store.TodayTurnover(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询营业额失败")
	}
	validOrderCount, err := s.store.TodayValidOrderCount(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询有效订单数失败")
	}
	totalOrderCount, err := s.store.TodayTotalOrderCount(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询总订单数失败")
	}
	newUsers, err := s.store.TodayNewUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询新增用户数失败")
	}

	completionRate := 0.0
	if totalOrderCount > 0 {
		completionRate = float64(validOrderCount) / float64(totalOrderCount)
	}
	unitPrice := 0.0
	if validOrderCount > 0 {
		unitPrice = turnover / float64(validOrderCount)
	}

	return &BusinessData{
		Turnover:            round2(turnover),
		ValidOrderCount:     validOrderCount,
		OrderCompletionRate: round2(completionRate),
		UnitPrice:           round2(unitPrice),
		NewUsers:            newUsers,
	}, nil
}

func (s *Service) OrderOverview(ctx context.Context) (*OrderOverview, error) {
	waiting, err := s.store.CountOrdersByStatus(ctx, 2)
	if err != nil {
		return nil, fmt.Errorf("查询待接单数失败")
	}
	delivered, err := s.store.CountOrdersByStatus(ctx, 3)
	if err != nil {
		return nil, fmt.Errorf("查询待派送数失败")
	}
	completed, err := s.store.CountOrdersByStatus(ctx, 5)
	if err != nil {
		return nil, fmt.Errorf("查询已完成订单数失败")
	}
	cancelled, err := s.store.CountOrdersByStatus(ctx, 6)
	if err != nil {
		return nil, fmt.Errorf("查询已取消订单数失败")
	}
	all, err := s.store.CountAllOrders(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询全部订单数失败")
	}

	return &OrderOverview{
		WaitingOrders:   waiting,
		DeliveredOrders: delivered,
		CompletedOrders: completed,
		CancelledOrders: cancelled,
		AllOrders:       all,
	}, nil
}

func (s *Service) DishOverview(ctx context.Context) (*Overview, error) {
	sold, err := s.store.CountDishByStatus(ctx, 1)
	if err != nil {
		return nil, fmt.Errorf("查询启售菜品数失败")
	}
	discontinued, err := s.store.CountDishByStatus(ctx, 0)
	if err != nil {
		return nil, fmt.Errorf("查询停售菜品数失败")
	}
	return &Overview{Sold: sold, Discontinued: discontinued}, nil
}

func (s *Service) SetmealOverview(ctx context.Context) (*Overview, error) {
	sold, err := s.store.CountSetmealByStatus(ctx, 1)
	if err != nil {
		return nil, fmt.Errorf("查询启售套餐数失败")
	}
	discontinued, err := s.store.CountSetmealByStatus(ctx, 0)
	if err != nil {
		return nil, fmt.Errorf("查询停售套餐数失败")
	}
	return &Overview{Sold: sold, Discontinued: discontinued}, nil
}

// === Report ===

func (s *Service) TurnoverReport(ctx context.Context, begin, end string) (*TurnoverReport, error) {
	dates := buildDateList(begin, end)
	turnoverMap, err := s.store.TurnoverByDateRange(ctx, begin, end)
	if err != nil {
		return nil, fmt.Errorf("查询营业额统计失败")
	}

	turnovers := make([]string, len(dates))
	for i, d := range dates {
		turnovers[i] = fmt.Sprintf("%.2f", turnoverMap[d])
	}
	return &TurnoverReport{
		DateList:     strings.Join(dates, ","),
		TurnoverList: strings.Join(turnovers, ","),
	}, nil
}

func (s *Service) UserReport(ctx context.Context, begin, end string) (*UserReport, error) {
	dates := buildDateList(begin, end)
	newUserMap, err := s.store.NewUserCountByDateRange(ctx, begin, end)
	if err != nil {
		return nil, fmt.Errorf("查询用户统计失败")
	}
	totalBefore, err := s.store.TotalUserCountBefore(ctx, begin)
	if err != nil {
		return nil, fmt.Errorf("查询用户统计失败")
	}

	newUsers := make([]string, len(dates))
	totalUsers := make([]string, len(dates))
	cumulative := totalBefore
	for i, d := range dates {
		count := newUserMap[d]
		cumulative += count
		newUsers[i] = fmt.Sprintf("%d", count)
		totalUsers[i] = fmt.Sprintf("%d", cumulative)
	}
	return &UserReport{
		DateList:      strings.Join(dates, ","),
		TotalUserList: strings.Join(totalUsers, ","),
		NewUserList:   strings.Join(newUsers, ","),
	}, nil
}

func (s *Service) OrderReport(ctx context.Context, begin, end string) (*OrderReport, error) {
	dates := buildDateList(begin, end)
	orderCountMap, err := s.store.OrderCountByDateRange(ctx, begin, end)
	if err != nil {
		return nil, fmt.Errorf("查询订单统计失败")
	}
	validMap, err := s.store.ValidOrderCountByDateRange(ctx, begin, end)
	if err != nil {
		return nil, fmt.Errorf("查询订单统计失败")
	}

	var totalOrder, totalValid int64
	orderCounts := make([]string, len(dates))
	validCounts := make([]string, len(dates))
	for i, d := range dates {
		oc := orderCountMap[d]
		voc := validMap[d]
		totalOrder += oc
		totalValid += voc
		orderCounts[i] = fmt.Sprintf("%d", oc)
		validCounts[i] = fmt.Sprintf("%d", voc)
	}

	completionRate := 0.0
	if totalOrder > 0 {
		completionRate = round2(float64(totalValid) / float64(totalOrder))
	}
	return &OrderReport{
		DateList:            strings.Join(dates, ","),
		OrderCountList:      strings.Join(orderCounts, ","),
		ValidOrderCountList: strings.Join(validCounts, ","),
		TotalOrderCount:     totalOrder,
		ValidOrderCount:     totalValid,
		OrderCompletionRate: completionRate,
	}, nil
}

func (s *Service) Top10Report(ctx context.Context, begin, end string) (*Top10Report, error) {
	rankings, err := s.store.Top10ByDateRange(ctx, begin, end)
	if err != nil {
		return nil, fmt.Errorf("查询销量排名失败")
	}
	names := make([]string, len(rankings))
	numbers := make([]string, len(rankings))
	for i, r := range rankings {
		names[i] = r.Name
		numbers[i] = fmt.Sprintf("%d", r.Total)
	}
	return &Top10Report{
		NameList:   strings.Join(names, ","),
		NumberList: strings.Join(numbers, ","),
	}, nil
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func buildDateList(begin, end string) []string {
	beginTime, err := time.Parse("2006-01-02", begin)
	if err != nil {
		return nil
	}
	endTime, err := time.Parse("2006-01-02", end)
	if err != nil {
		return nil
	}
	var dates []string
	for d := beginTime; !d.After(endTime); d = d.AddDate(0, 0, 1) {
		dates = append(dates, d.Format("2006-01-02"))
	}
	return dates
}

// ExportExcel 导出运营数据报表。
func (s *Service) ExportExcel(ctx context.Context) (_ *excelize.File, err error) {
	f := excelize.NewFile()
	defer func() {
		if err != nil {
			_ = f.Close()
		}
	}()

	business, err := s.BusinessData(ctx)
	if err != nil {
		return nil, err
	}
	_ = f.SetCellValue("Sheet1", "A1", "今日数据概览")
	_ = f.SetCellValue("Sheet1", "A2", "营业额")
	_ = f.SetCellValue("Sheet1", "B2", business.Turnover)
	_ = f.SetCellValue("Sheet1", "A3", "有效订单数")
	_ = f.SetCellValue("Sheet1", "B3", business.ValidOrderCount)
	_ = f.SetCellValue("Sheet1", "A4", "订单完成率")
	_ = f.SetCellValue("Sheet1", "B4", business.OrderCompletionRate)
	_ = f.SetCellValue("Sheet1", "A5", "客单价")
	_ = f.SetCellValue("Sheet1", "B5", business.UnitPrice)
	_ = f.SetCellValue("Sheet1", "A6", "新增用户数")
	_ = f.SetCellValue("Sheet1", "B6", business.NewUsers)

	overview, err := s.OrderOverview(ctx)
	if err != nil {
		return nil, err
	}
	_ = f.SetCellValue("Sheet1", "A8", "订单概览")
	_ = f.SetCellValue("Sheet1", "A9", "待接单")
	_ = f.SetCellValue("Sheet1", "B9", overview.WaitingOrders)
	_ = f.SetCellValue("Sheet1", "A10", "待派送")
	_ = f.SetCellValue("Sheet1", "B10", overview.DeliveredOrders)
	_ = f.SetCellValue("Sheet1", "A11", "已完成")
	_ = f.SetCellValue("Sheet1", "B11", overview.CompletedOrders)
	_ = f.SetCellValue("Sheet1", "A12", "已取消")
	_ = f.SetCellValue("Sheet1", "B12", overview.CancelledOrders)
	_ = f.SetCellValue("Sheet1", "A13", "全部订单")
	_ = f.SetCellValue("Sheet1", "B13", overview.AllOrders)

	dish, err := s.DishOverview(ctx)
	if err != nil {
		return nil, err
	}
	setmeal, err := s.SetmealOverview(ctx)
	if err != nil {
		return nil, err
	}
	_ = f.SetCellValue("Sheet1", "A15", "菜品/套餐概览")
	_ = f.SetCellValue("Sheet1", "A16", "启售菜品")
	_ = f.SetCellValue("Sheet1", "B16", dish.Sold)
	_ = f.SetCellValue("Sheet1", "A17", "停售菜品")
	_ = f.SetCellValue("Sheet1", "B17", dish.Discontinued)
	_ = f.SetCellValue("Sheet1", "A18", "启售套餐")
	_ = f.SetCellValue("Sheet1", "B18", setmeal.Sold)
	_ = f.SetCellValue("Sheet1", "A19", "停售套餐")
	_ = f.SetCellValue("Sheet1", "B19", setmeal.Discontinued)

	_ = f.SetSheetName("Sheet1", "运营数据报表")
	return f, nil
}
