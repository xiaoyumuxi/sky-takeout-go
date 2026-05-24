package service

import (
	"fmt"
	"math"
	"sky-takeout-go/internal/repository"
	"sky-takeout-go/internal/vo"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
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

func (s *ReportService) GetDishOverview() (*vo.OverviewVO, error) {
	sold, err := s.reportRepository.CountDishByStatus(1)
	if err != nil {
		return nil, fmt.Errorf("查询启售菜品数失败")
	}

	discontinued, err := s.reportRepository.CountDishByStatus(0)
	if err != nil {
		return nil, fmt.Errorf("查询停售菜品数失败")
	}

	return &vo.OverviewVO{
		Sold:         sold,
		Discontinued: discontinued,
	}, nil
}

func (s *ReportService) GetSetmealOverview() (*vo.OverviewVO, error) {
	sold, err := s.reportRepository.CountSetmealByStatus(1)
	if err != nil {
		return nil, fmt.Errorf("查询启售套餐数失败")
	}

	discontinued, err := s.reportRepository.CountSetmealByStatus(0)
	if err != nil {
		return nil, fmt.Errorf("查询停售套餐数失败")
	}

	return &vo.OverviewVO{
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
		voc := validOrderCountMap[d]
		totalOrderCount += oc
		totalValidOrderCount += voc
		orderCountStrs[i] = fmt.Sprintf("%d", oc)
		validOrderCountStrs[i] = fmt.Sprintf("%d", voc)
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

func (s *ReportService) ExportExcel() (_ *excelize.File, err error) {
	f := excelize.NewFile()
	defer func() {
		if err != nil {
			_ = f.Close()
		}
	}()

	business, err := s.GetBusinessData()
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

	overview, err := s.GetOrderOverview()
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

	dish, err := s.GetDishOverview()
	if err != nil {
		return nil, err
	}
	setmeal, err := s.GetSetmealOverview()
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

// === Chart APIs ===

func (s *ReportService) GetAmountCollect(date string) (*vo.AmountCollectVO, error) {
	payTotal, err := s.reportRepository.GetPaidAmountByDate(date)
	if err != nil {
		return nil, err
	}
	noPayTotal, err := s.reportRepository.GetUnpaidAmountByDate(date)
	if err != nil {
		return nil, err
	}
	personCount, err := s.reportRepository.GetPersonCountByDate(date)
	if err != nil {
		return nil, err
	}
	return &vo.AmountCollectVO{
		PayTotal:    math.Round(payTotal*100) / 100,
		NoPayTotal:  math.Round(noPayTotal*100) / 100,
		TotalPerson: personCount,
	}, nil
}

func (s *ReportService) GetDayCollect(begin, end string) (*vo.AmountCollectVO, error) {
	// Aggregate over date range: sum all amounts, count distinct users
	dates := buildDateList(begin, end)
	var payTotal, noPayTotal float64
	var totalPerson int64
	for _, d := range dates {
		pt, _ := s.reportRepository.GetPaidAmountByDate(d)
		npt, _ := s.reportRepository.GetUnpaidAmountByDate(d)
		pc, _ := s.reportRepository.GetPersonCountByDate(d)
		payTotal += pt
		noPayTotal += npt
		totalPerson += pc
	}
	return &vo.AmountCollectVO{
		PayTotal:    math.Round(payTotal*100) / 100,
		NoPayTotal:  math.Round(noPayTotal*100) / 100,
		TotalPerson: totalPerson,
	}, nil
}

func (s *ReportService) GetHourCollect(dataType int, date string) (*vo.HourCollectVO, error) {
	hours := make([]string, 0, 24)
	for h := 0; h < 24; h++ {
		hours = append(hours, fmt.Sprintf("%02d:00", h))
	}

	series := make([]float64, 24)
	if dataType == 1 {
		// 按金额
		results, err := s.reportRepository.GetHourlyAmountByDate(date)
		if err != nil {
			return nil, err
		}
		for _, r := range results {
			if r.Hour >= 0 && r.Hour < 24 {
				series[r.Hour] = math.Round(r.Amount*100) / 100
			}
		}
	} else {
		// 按单数
		results, err := s.reportRepository.GetHourlyCountByDate(date)
		if err != nil {
			return nil, err
		}
		for _, r := range results {
			if r.Hour >= 0 && r.Hour < 24 {
				series[r.Hour] = float64(r.Count)
			}
		}
	}

	return &vo.HourCollectVO{
		Xaxis:  hours,
		Series: series,
	}, nil
}

func (s *ReportService) GetDayAmountCollect(dataType int, begin, end string) (*vo.HourCollectVO, error) {
	// For date range, aggregate by day instead of hour
	dates := buildDateList(begin, end)
	if dates == nil {
		return &vo.HourCollectVO{Xaxis: []string{}, Series: []float64{}}, nil
	}

	xaxis := make([]string, len(dates))
	series := make([]float64, len(dates))
	for i, d := range dates {
		xaxis[i] = d
		if dataType == 1 {
			pt, err := s.reportRepository.GetPaidAmountByDate(d)
			if err == nil {
				series[i] = math.Round(pt*100) / 100
			}
		} else {
			results, err := s.reportRepository.GetHourlyCountByDate(d)
			if err == nil {
				var total int64
				for _, r := range results {
					total += r.Count
				}
				series[i] = float64(total)
			}
		}
	}

	return &vo.HourCollectVO{
		Xaxis:  xaxis,
		Series: series,
	}, nil
}

func (s *ReportService) GetPayTypeCollect(date string) ([]vo.PayTypeItemVO, error) {
	results, err := s.reportRepository.GetPayMethodStatsByDate(date)
	if err != nil {
		return nil, err
	}

	var total float64
	for _, r := range results {
		total += r.Amount
	}

	items := make([]vo.PayTypeItemVO, 0, len(results))
	for _, r := range results {
		name := "微信"
		if r.PayMethod == 2 {
			name = "支付宝"
		}
		percent := 0.0
		if total > 0 {
			percent = math.Round(r.Amount/total*10000) / 100
		}
		items = append(items, vo.PayTypeItemVO{
			Name:    name,
			Percent: percent,
			Value:   math.Round(r.Amount*100) / 100,
		})
	}

	return items, nil
}

func (s *ReportService) GetDatePayTypeCollect(begin, end string) ([]vo.PayTypeItemVO, error) {
	results, err := s.reportRepository.GetPayMethodStatsByDateRange(begin, end)
	if err != nil {
		return nil, err
	}

	var total float64
	for _, r := range results {
		total += r.Amount
	}

	items := make([]vo.PayTypeItemVO, 0, len(results))
	for _, r := range results {
		name := "微信"
		if r.PayMethod == 2 {
			name = "支付宝"
		}
		percent := 0.0
		if total > 0 {
			percent = math.Round(r.Amount/total*10000) / 100
		}
		items = append(items, vo.PayTypeItemVO{
			Name:    name,
			Percent: percent,
			Value:   math.Round(r.Amount*100) / 100,
		})
	}

	return items, nil
}

func (s *ReportService) GetPrivilegeCollect(date string) (*vo.PrivilegeVO, error) {
	// 目前没有优惠相关数据表，返回空
	return &vo.PrivilegeVO{DataList: []vo.PayTypeItemVO{}}, nil
}

func (s *ReportService) GetPrivilegeByDate(begin, end string) (*vo.PrivilegeVO, error) {
	return &vo.PrivilegeVO{DataList: []vo.PayTypeItemVO{}}, nil
}

func (s *ReportService) GetCategoryCollect(dataType int, date string) ([]vo.PayTypeItemVO, error) {
	results, err := s.reportRepository.GetCategorySalesByDate(date)
	if err != nil {
		return nil, err
	}

	var total float64
	for _, r := range results {
		if dataType == 1 {
			total += r.Value
		} else {
			total += float64(r.Count)
		}
	}

	items := make([]vo.PayTypeItemVO, 0, len(results))
	for _, r := range results {
		val := r.Value
		if dataType != 1 {
			val = float64(r.Count)
		}
		percent := 0.0
		if total > 0 {
			percent = math.Round(val/total*10000) / 100
		}
		items = append(items, vo.PayTypeItemVO{
			Name:    r.Name,
			Percent: percent,
			Value:   math.Round(val*100) / 100,
		})
	}

	return items, nil
}

func (s *ReportService) GetDateCategoryCollect(dataType int, begin, end string) ([]vo.PayTypeItemVO, error) {
	results, err := s.reportRepository.GetCategorySalesByDateRange(begin, end)
	if err != nil {
		return nil, err
	}

	var total float64
	for _, r := range results {
		if dataType == 1 {
			total += r.Value
		} else {
			total += float64(r.Count)
		}
	}

	items := make([]vo.PayTypeItemVO, 0, len(results))
	for _, r := range results {
		val := r.Value
		if dataType != 1 {
			val = float64(r.Count)
		}
		percent := 0.0
		if total > 0 {
			percent = math.Round(val/total*10000) / 100
		}
		items = append(items, vo.PayTypeItemVO{
			Name:    r.Name,
			Percent: percent,
			Value:   math.Round(val*100) / 100,
		})
	}

	return items, nil
}

func (s *ReportService) GetCurrentDishRank(date string) (*vo.HourCollectVO, error) {
	results, err := s.reportRepository.GetDishRankingByDate(date)
	if err != nil {
		return nil, err
	}

	xaxis := make([]string, len(results))
	series := make([]float64, len(results))
	for i, r := range results {
		xaxis[i] = r.Name
		series[i] = math.Round(r.Total*100) / 100
	}

	return &vo.HourCollectVO{Xaxis: xaxis, Series: series}, nil
}

func (s *ReportService) GetDishRankForDate(begin, end string) (*vo.HourCollectVO, error) {
	results, err := s.reportRepository.GetDishRankingByDateRange(begin, end)
	if err != nil {
		return nil, err
	}

	xaxis := make([]string, len(results))
	series := make([]float64, len(results))
	for i, r := range results {
		xaxis[i] = r.Name
		series[i] = math.Round(r.Total*100) / 100
	}

	return &vo.HourCollectVO{Xaxis: xaxis, Series: series}, nil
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
