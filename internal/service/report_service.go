package service

import (
	"fmt"
	"math"
	"sky-takeout-go/internal/repository"
	"sky-takeout-go/internal/vo"
	"strings"
	"time"
)

type ReportService struct {
	reportRepository *repository.ReportRepository
}

func NewReportService(reportRepository *repository.ReportRepository) *ReportService {
	return &ReportService{
		reportRepository: reportRepository,
	}
}

// === Workspace ===

func (s *ReportService) GetBusinessData() (*vo.BusinessDataVO, error) {
	turnover, err := s.reportRepository.GetTodayTurnover()
	if err != nil {
		return nil, fmt.Errorf("查询营业额失败")
	}

	validOrderCount, err := s.reportRepository.GetTodayValidOrderCount()
	if err != nil {
		return nil, fmt.Errorf("查询有效订单数失败")
	}

	totalOrderCount, err := s.reportRepository.GetTodayTotalOrderCount()
	if err != nil {
		return nil, fmt.Errorf("查询总订单数失败")
	}

	newUsers, err := s.reportRepository.GetTodayNewUsers()
	if err != nil {
		return nil, fmt.Errorf("查询新增用户数失败")
	}

	orderCompletionRate := 0.0
	if totalOrderCount > 0 {
		orderCompletionRate = float64(validOrderCount) / float64(totalOrderCount)
	}

	unitPrice := 0.0
	if validOrderCount > 0 {
		unitPrice = turnover / float64(validOrderCount)
	}

	return &vo.BusinessDataVO{
		Turnover:            math.Round(turnover*100) / 100,
		ValidOrderCount:     validOrderCount,
		OrderCompletionRate: math.Round(orderCompletionRate*100) / 100,
		UnitPrice:           math.Round(unitPrice*100) / 100,
		NewUsers:            newUsers,
	}, nil
}

func (s *ReportService) GetOrderOverview() (*vo.OrderOverviewVO, error) {
	waitingOrders, err := s.reportRepository.CountOrdersByStatus(2)
	if err != nil {
		return nil, fmt.Errorf("查询待接单数失败")
	}

	deliveredOrders, err := s.reportRepository.CountOrdersByStatus(3)
	if err != nil {
		return nil, fmt.Errorf("查询待派送数失败")
	}

	completedOrders, err := s.reportRepository.CountOrdersByStatus(5)
	if err != nil {
		return nil, fmt.Errorf("查询已完成订单数失败")
	}

	cancelledOrders, err := s.reportRepository.CountOrdersByStatus(6)
	if err != nil {
		return nil, fmt.Errorf("查询已取消订单数失败")
	}

	allOrders, err := s.reportRepository.CountAllOrders()
	if err != nil {
		return nil, fmt.Errorf("查询全部订单数失败")
	}

	return &vo.OrderOverviewVO{
		WaitingOrders:   waitingOrders,
		DeliveredOrders: deliveredOrders,
		CompletedOrders: completedOrders,
		CancelledOrders: cancelledOrders,
		AllOrders:       allOrders,
	}, nil
}

func (s *ReportService) GetDishOverview() (*vo.DishOverviewVO, error) {
	sold, err := s.reportRepository.CountDishByStatus(1)
	if err != nil {
		return nil, fmt.Errorf("查询启售菜品数失败")
	}

	discontinued, err := s.reportRepository.CountDishByStatus(0)
	if err != nil {
		return nil, fmt.Errorf("查询停售菜品数失败")
	}

	return &vo.DishOverviewVO{
		Sold:         sold,
		Discontinued: discontinued,
	}, nil
}

func (s *ReportService) GetSetmealOverview() (*vo.DishOverviewVO, error) {
	sold, err := s.reportRepository.CountSetmealByStatus(1)
	if err != nil {
		return nil, fmt.Errorf("查询启售套餐数失败")
	}

	discontinued, err := s.reportRepository.CountSetmealByStatus(0)
	if err != nil {
		return nil, fmt.Errorf("查询停售套餐数失败")
	}

	return &vo.DishOverviewVO{
		Sold:         sold,
		Discontinued: discontinued,
	}, nil
}

// === Report ===

func (s *ReportService) GetTurnoverReport(begin, end string) (*vo.TurnoverReportVO, error) {
	dateList := buildDateList(begin, end)
	turnoverMap, err := s.reportRepository.GetTurnoverByDateRange(begin, end)
	if err != nil {
		return nil, fmt.Errorf("查询营业额统计失败")
	}

	turnoverStrs := make([]string, len(dateList))
	for i, d := range dateList {
		turnoverStrs[i] = fmt.Sprintf("%.2f", turnoverMap[d])
	}

	return &vo.TurnoverReportVO{
		DateList:     strings.Join(dateList, ","),
		TurnoverList: strings.Join(turnoverStrs, ","),
	}, nil
}

func (s *ReportService) GetUserReport(begin, end string) (*vo.UserReportVO, error) {
	dateList := buildDateList(begin, end)
	newUserMap, err := s.reportRepository.GetNewUserCountByDateRange(begin, end)
	if err != nil {
		return nil, fmt.Errorf("查询用户统计失败")
	}

	totalBefore, err := s.reportRepository.GetTotalUserCountBefore(begin)
	if err != nil {
		return nil, fmt.Errorf("查询用户统计失败")
	}

	newUserStrs := make([]string, len(dateList))
	totalUserStrs := make([]string, len(dateList))
	cumulative := totalBefore
	for i, d := range dateList {
		count := newUserMap[d]
		cumulative += count
		newUserStrs[i] = fmt.Sprintf("%d", count)
		totalUserStrs[i] = fmt.Sprintf("%d", cumulative)
	}

	return &vo.UserReportVO{
		DateList:      strings.Join(dateList, ","),
		TotalUserList: strings.Join(totalUserStrs, ","),
		NewUserList:   strings.Join(newUserStrs, ","),
	}, nil
}

func (s *ReportService) GetOrderReport(begin, end string) (*vo.OrderReportVO, error) {
	dateList := buildDateList(begin, end)
	orderCountMap, err := s.reportRepository.GetOrderCountByDateRange(begin, end)
	if err != nil {
		return nil, fmt.Errorf("查询订单统计失败")
	}

	validOrderCountMap, err := s.reportRepository.GetValidOrderCountByDateRange(begin, end)
	if err != nil {
		return nil, fmt.Errorf("查询订单统计失败")
	}

	var totalOrderCount, totalValidOrderCount int64
	orderCountStrs := make([]string, len(dateList))
	validOrderCountStrs := make([]string, len(dateList))

	for i, d := range dateList {
		oc := orderCountMap[d]
		vo := validOrderCountMap[d]
		totalOrderCount += oc
		totalValidOrderCount += vo
		orderCountStrs[i] = fmt.Sprintf("%d", oc)
		validOrderCountStrs[i] = fmt.Sprintf("%d", vo)
	}

	completionRate := 0.0
	if totalOrderCount > 0 {
		completionRate = math.Round(float64(totalValidOrderCount)/float64(totalOrderCount)*100) / 100
	}

	return &vo.OrderReportVO{
		DateList:            strings.Join(dateList, ","),
		OrderCountList:      strings.Join(orderCountStrs, ","),
		ValidOrderCountList: strings.Join(validOrderCountStrs, ","),
		TotalOrderCount:     totalOrderCount,
		ValidOrderCount:     totalValidOrderCount,
		OrderCompletionRate: completionRate,
	}, nil
}

func (s *ReportService) GetTop10Report(begin, end string) (*vo.Top10ReportVO, error) {
	rankings, err := s.reportRepository.GetTop10ByDateRange(begin, end)
	if err != nil {
		return nil, fmt.Errorf("查询销量排名失败")
	}

	nameList := make([]string, len(rankings))
	numberList := make([]string, len(rankings))
	for i, r := range rankings {
		nameList[i] = r.Name
		numberList[i] = fmt.Sprintf("%d", r.Total)
	}

	return &vo.Top10ReportVO{
		NameList:   strings.Join(nameList, ","),
		NumberList: strings.Join(numberList, ","),
	}, nil
}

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
