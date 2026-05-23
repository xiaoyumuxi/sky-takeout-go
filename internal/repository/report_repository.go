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
		Select("name, SUM(number) AS total").
		Joins("JOIN orders ON orders.id = order_detail.order_id").
		Where("orders.status = 5 AND DATE(orders.order_time) BETWEEN ? AND ?", begin, end).
		Group("order_detail.name").
		Order("total DESC").
		Limit(10).
		Scan(&results).Error
	return results, err
}
