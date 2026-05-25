package repository

import (
	"sky-takeout-go/internal/model"
	"time"

	"gorm.io/gorm"
)

type ReportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) *ReportRepository {
	return &ReportRepository{
		db: db,
	}
}

// === Workspace queries ===

func (r *ReportRepository) GetTodayTurnover() (float64, error) {
	var total float64
	today := time.Now().Format("2006-01-02")
	err := r.db.Model(&model.Orders{}).
		Where("DATE(order_time) = ? AND status = 5", today).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error
	return total, err
}

func (r *ReportRepository) GetTodayValidOrderCount() (int64, error) {
	var count int64
	today := time.Now().Format("2006-01-02")
	err := r.db.Model(&model.Orders{}).
		Where("DATE(order_time) = ? AND status = 5", today).
		Count(&count).Error
	return count, err
}

func (r *ReportRepository) GetTodayTotalOrderCount() (int64, error) {
	var count int64
	today := time.Now().Format("2006-01-02")
	err := r.db.Model(&model.Orders{}).
		Where("DATE(order_time) = ?", today).
		Count(&count).Error
	return count, err
}

func (r *ReportRepository) GetTodayNewUsers() (int64, error) {
	var count int64
	today := time.Now().Format("2006-01-02")
	err := r.db.Model(&model.User{}).
		Where("DATE(create_time) = ?", today).
		Count(&count).Error
	return count, err
}

// === Order overview ===

func (r *ReportRepository) CountOrdersByStatus(status int) (int64, error) {
	var count int64
	err := r.db.Model(&model.Orders{}).
		Where("status = ?", status).
		Count(&count).Error
	return count, err
}

func (r *ReportRepository) CountAllOrders() (int64, error) {
	var count int64
	err := r.db.Model(&model.Orders{}).
		Count(&count).Error
	return count, err
}

// === Dish/Setmeal overview ===

func (r *ReportRepository) CountDishByStatus(status int) (int64, error) {
	var count int64
	err := r.db.Model(&model.Dish{}).
		Where("status = ?", status).
		Count(&count).Error
	return count, err
}

func (r *ReportRepository) CountSetmealByStatus(status int) (int64, error) {
	var count int64
	err := r.db.Model(&model.Setmeal{}).
		Where("status = ?", status).
		Count(&count).Error
	return count, err
}

// === Report: turnover by day ===

type DayAmount struct {
	Date   string
	Amount float64
}

func (r *ReportRepository) GetTurnoverByDateRange(begin, end string) (map[string]float64, error) {
	var results []DayAmount
	err := r.db.Model(&model.Orders{}).
		Select("DATE(order_time) AS date, COALESCE(SUM(amount), 0) AS amount").
		Where("DATE(order_time) BETWEEN ? AND ? AND status = 5", begin, end).
		Group("DATE(order_time)").
		Order("DATE(order_time) ASC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	m := make(map[string]float64, len(results))
	for _, r := range results {
		m[r.Date] = r.Amount
	}
	return m, nil
}

// === Report: new user count by day ===

type DayCount struct {
	Date  string
	Count int64
}

func (r *ReportRepository) GetNewUserCountByDateRange(begin, end string) (map[string]int64, error) {
	var results []DayCount
	err := r.db.Model(&model.User{}).
		Select("DATE(create_time) AS date, COUNT(*) AS count").
		Where("DATE(create_time) BETWEEN ? AND ?", begin, end).
		Group("DATE(create_time)").
		Order("DATE(create_time) ASC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	m := make(map[string]int64, len(results))
	for _, r := range results {
		m[r.Date] = r.Count
	}
	return m, nil
}

func (r *ReportRepository) GetTotalUserCountBefore(date string) (int64, error) {
	var count int64
	err := r.db.Model(&model.User{}).
		Where("DATE(create_time) < ?", date).
		Count(&count).Error
	return count, err
}

// === Report: order count by day ===

func (r *ReportRepository) GetOrderCountByDateRange(begin, end string) (map[string]int64, error) {
	var results []DayCount
	err := r.db.Model(&model.Orders{}).
		Select("DATE(order_time) AS date, COUNT(*) AS count").
		Where("DATE(order_time) BETWEEN ? AND ?", begin, end).
		Group("DATE(order_time)").
		Order("DATE(order_time) ASC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	m := make(map[string]int64, len(results))
	for _, r := range results {
		m[r.Date] = r.Count
	}
	return m, nil
}

func (r *ReportRepository) GetValidOrderCountByDateRange(begin, end string) (map[string]int64, error) {
	var results []DayCount
	err := r.db.Model(&model.Orders{}).
		Select("DATE(order_time) AS date, COUNT(*) AS count").
		Where("DATE(order_time) BETWEEN ? AND ? AND status = 5", begin, end).
		Group("DATE(order_time)").
		Order("DATE(order_time) ASC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	m := make(map[string]int64, len(results))
	for _, r := range results {
		m[r.Date] = r.Count
	}
	return m, nil
}

// === Report: top 10 sales by date range ===

type SalesRanking struct {
	Name  string
	Total int64
}

func (r *ReportRepository) GetTop10ByDateRange(begin, end string) ([]SalesRanking, error) {
	var results []SalesRanking
	err := r.db.Table("order_detail").
		Select("order_detail.name, SUM(order_detail.number) AS total").
		Joins("JOIN orders ON orders.id = order_detail.order_id").
		Where("orders.status = 5 AND DATE(orders.order_time) BETWEEN ? AND ?", begin, end).
		Group("order_detail.name").
		Order("total DESC").
		Limit(10).
		Scan(&results).Error
	return results, err
}

// === Chart queries ===

// HourAmount 按小时聚合金额
type HourAmount struct {
	Hour   int
	Amount float64
}

// HourCount 按小时聚合单数
type HourCount struct {
	Hour  int
	Count int64
}

func (r *ReportRepository) GetHourlyAmountByDate(date string) ([]HourAmount, error) {
	var results []HourAmount
	err := r.db.Model(&model.Orders{}).
		Select("EXTRACT(HOUR FROM order_time)::int AS hour, COALESCE(SUM(amount), 0) AS amount").
		Where("DATE(order_time) = ? AND status = 5", date).
		Group("hour").
		Order("hour ASC").
		Scan(&results).Error
	return results, err
}

func (r *ReportRepository) GetHourlyCountByDate(date string) ([]HourCount, error) {
	var results []HourCount
	err := r.db.Model(&model.Orders{}).
		Select("EXTRACT(HOUR FROM order_time)::int AS hour, COUNT(*) AS count").
		Where("DATE(order_time) = ? AND status = 5", date).
		Group("hour").
		Order("hour ASC").
		Scan(&results).Error
	return results, err
}

// PayMethodCount 支付方式聚合
type PayMethodCount struct {
	PayMethod int
	Amount    float64
}

func (r *ReportRepository) GetPayMethodStatsByDate(date string) ([]PayMethodCount, error) {
	var results []PayMethodCount
	err := r.db.Model(&model.Orders{}).
		Select("pay_method, COALESCE(SUM(amount), 0) AS amount").
		Where("DATE(order_time) = ? AND status = 5", date).
		Group("pay_method").
		Scan(&results).Error
	return results, err
}

func (r *ReportRepository) GetPayMethodStatsByDateRange(begin, end string) ([]PayMethodCount, error) {
	var results []PayMethodCount
	err := r.db.Model(&model.Orders{}).
		Select("pay_method, COALESCE(SUM(amount), 0) AS amount").
		Where("DATE(order_time) BETWEEN ? AND ? AND status = 5", begin, end).
		Group("pay_method").
		Scan(&results).Error
	return results, err
}

func (r *ReportRepository) GetDailyAmountCollect(date string) (*model.Orders, error) {
	var result model.Orders
	err := r.db.Model(&model.Orders{}).
		Select("COALESCE(SUM(amount), 0) AS amount, COUNT(*) AS tableware_number").
		Where("DATE(order_time) = ?", date).
		Scan(&result).Error
	return &result, err
}

func (r *ReportRepository) GetPaidAmountByDate(date string) (float64, error) {
	var total float64
	err := r.db.Model(&model.Orders{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("DATE(order_time) = ? AND status = 5", date).
		Scan(&total).Error
	return total, err
}

func (r *ReportRepository) GetUnpaidAmountByDate(date string) (float64, error) {
	var total float64
	err := r.db.Model(&model.Orders{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("DATE(order_time) = ? AND status != 5 AND status != 6", date).
		Scan(&total).Error
	return total, err
}

func (r *ReportRepository) GetPersonCountByDate(date string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Orders{}).
		Where("DATE(order_time) = ?", date).
		Select("COUNT(DISTINCT user_id)").
		Scan(&count).Error
	return count, err
}

// CategorySales 分类销售聚合
type CategorySales struct {
	Name  string
	Value float64
	Count int64
}

func (r *ReportRepository) GetCategorySalesByDate(date string) ([]CategorySales, error) {
	var results []CategorySales
	err := r.db.Table("order_detail").
		Select("order_detail.name, SUM(order_detail.amount) AS value, SUM(order_detail.number) AS count").
		Joins("JOIN orders ON orders.id = order_detail.order_id").
		Where("DATE(orders.order_time) = ? AND orders.status = 5", date).
		Group("order_detail.name").
		Order("value DESC").
		Scan(&results).Error
	return results, err
}

func (r *ReportRepository) GetCategorySalesByDateRange(begin, end string) ([]CategorySales, error) {
	var results []CategorySales
	err := r.db.Table("order_detail").
		Select("order_detail.name, SUM(order_detail.amount) AS value, SUM(order_detail.number) AS count").
		Joins("JOIN orders ON orders.id = order_detail.order_id").
		Where("DATE(orders.order_time) BETWEEN ? AND ? AND orders.status = 5", begin, end).
		Group("order_detail.name").
		Order("value DESC").
		Scan(&results).Error
	return results, err
}

// DishSalesRanking 菜品销售排行
type DishSalesRanking struct {
	Name  string
	Total float64
	Count int64
}

func (r *ReportRepository) GetDishRankingByDate(date string) ([]DishSalesRanking, error) {
	var results []DishSalesRanking
	err := r.db.Table("order_detail").
		Select("order_detail.name, SUM(order_detail.amount) AS total, SUM(order_detail.number) AS count").
		Joins("JOIN orders ON orders.id = order_detail.order_id").
		Where("DATE(orders.order_time) = ? AND orders.status = 5", date).
		Group("order_detail.name").
		Order("total DESC").
		Limit(20).
		Scan(&results).Error
	return results, err
}

func (r *ReportRepository) GetDishRankingByDateRange(begin, end string) ([]DishSalesRanking, error) {
	var results []DishSalesRanking
	err := r.db.Table("order_detail").
		Select("order_detail.name, SUM(order_detail.amount) AS total, SUM(order_detail.number) AS count").
		Joins("JOIN orders ON orders.id = order_detail.order_id").
		Where("DATE(orders.order_time) BETWEEN ? AND ? AND orders.status = 5", begin, end).
		Group("order_detail.name").
		Order("total DESC").
		Limit(20).
		Scan(&results).Error
	return results, err
}

// DateAmount 按日期聚合金额
type DateAmount struct {
	Date   string
	Amount float64
	Count  int64
}

func (r *ReportRepository) GetAmountByDateRange(begin, end string) ([]DateAmount, error) {
	var results []DateAmount
	err := r.db.Model(&model.Orders{}).
		Select("DATE(order_time) AS date, COALESCE(SUM(amount), 0) AS amount, COUNT(*) AS count").
		Where("DATE(order_time) BETWEEN ? AND ? AND status = 5", begin, end).
		Group("DATE(order_time)").
		Order("DATE(order_time) ASC").
		Scan(&results).Error
	return results, err
}

func (r *ReportRepository) GetAmountByDateRangeWithType(begin, end string) ([]DateAmount, error) {
	return r.GetAmountByDateRange(begin, end)
}
