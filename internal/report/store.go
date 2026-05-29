package report

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// Store 封装数据统计相关查询。所有查询按表名直接聚合，不依赖其他领域包。
type Store struct {
	db *gorm.DB
}

// NewStore 创建报表 Store。
func NewStore(db *gorm.DB) *Store { return &Store{db: db} }

// === Workspace queries ===

func (s *Store) TodayTurnover(ctx context.Context) (float64, error) {
	var total float64
	today := time.Now().Format("2006-01-02")
	err := s.db.WithContext(ctx).Table("orders").
		Where("DATE(order_time) = ? AND status = 5", today).
		Select("COALESCE(SUM(amount), 0)").Scan(&total).Error
	return total, err
}

func (s *Store) TodayValidOrderCount(ctx context.Context) (int64, error) {
	var count int64
	today := time.Now().Format("2006-01-02")
	err := s.db.WithContext(ctx).Table("orders").
		Where("DATE(order_time) = ? AND status = 5", today).Count(&count).Error
	return count, err
}

func (s *Store) TodayTotalOrderCount(ctx context.Context) (int64, error) {
	var count int64
	today := time.Now().Format("2006-01-02")
	err := s.db.WithContext(ctx).Table("orders").
		Where("DATE(order_time) = ?", today).Count(&count).Error
	return count, err
}

func (s *Store) TodayNewUsers(ctx context.Context) (int64, error) {
	var count int64
	today := time.Now().Format("2006-01-02")
	err := s.db.WithContext(ctx).Table(`"user"`).
		Where("DATE(create_time) = ?", today).Count(&count).Error
	return count, err
}

// === Order overview ===

func (s *Store) CountOrdersByStatus(ctx context.Context, status int) (int64, error) {
	var count int64
	err := s.db.WithContext(ctx).Table("orders").Where("status = ?", status).Count(&count).Error
	return count, err
}

func (s *Store) CountAllOrders(ctx context.Context) (int64, error) {
	var count int64
	err := s.db.WithContext(ctx).Table("orders").Count(&count).Error
	return count, err
}

// === Dish/Setmeal overview ===

func (s *Store) CountDishByStatus(ctx context.Context, status int) (int64, error) {
	var count int64
	err := s.db.WithContext(ctx).Table("dish").Where("status = ?", status).Count(&count).Error
	return count, err
}

func (s *Store) CountSetmealByStatus(ctx context.Context, status int) (int64, error) {
	var count int64
	err := s.db.WithContext(ctx).Table("setmeal").Where("status = ?", status).Count(&count).Error
	return count, err
}

// dayAmount 按日期聚合金额。
type dayAmount struct {
	Date   string
	Amount float64
}

// dayCount 按日期聚合数量。
type dayCount struct {
	Date  string
	Count int64
}

func (s *Store) TurnoverByDateRange(ctx context.Context, begin, end string) (map[string]float64, error) {
	var results []dayAmount
	err := s.db.WithContext(ctx).Table("orders").
		Select("DATE(order_time) AS date, COALESCE(SUM(amount), 0) AS amount").
		Where("DATE(order_time) BETWEEN ? AND ? AND status = 5", begin, end).
		Group("DATE(order_time)").Order("DATE(order_time) ASC").Scan(&results).Error
	if err != nil {
		return nil, err
	}
	m := make(map[string]float64, len(results))
	for _, r := range results {
		m[r.Date] = r.Amount
	}
	return m, nil
}

func (s *Store) NewUserCountByDateRange(ctx context.Context, begin, end string) (map[string]int64, error) {
	var results []dayCount
	err := s.db.WithContext(ctx).Table(`"user"`).
		Select("DATE(create_time) AS date, COUNT(*) AS count").
		Where("DATE(create_time) BETWEEN ? AND ?", begin, end).
		Group("DATE(create_time)").Order("DATE(create_time) ASC").Scan(&results).Error
	if err != nil {
		return nil, err
	}
	m := make(map[string]int64, len(results))
	for _, r := range results {
		m[r.Date] = r.Count
	}
	return m, nil
}

func (s *Store) TotalUserCountBefore(ctx context.Context, date string) (int64, error) {
	var count int64
	err := s.db.WithContext(ctx).Table(`"user"`).
		Where("DATE(create_time) < ?", date).Count(&count).Error
	return count, err
}

func (s *Store) OrderCountByDateRange(ctx context.Context, begin, end string) (map[string]int64, error) {
	var results []dayCount
	err := s.db.WithContext(ctx).Table("orders").
		Select("DATE(order_time) AS date, COUNT(*) AS count").
		Where("DATE(order_time) BETWEEN ? AND ?", begin, end).
		Group("DATE(order_time)").Order("DATE(order_time) ASC").Scan(&results).Error
	if err != nil {
		return nil, err
	}
	m := make(map[string]int64, len(results))
	for _, r := range results {
		m[r.Date] = r.Count
	}
	return m, nil
}

func (s *Store) ValidOrderCountByDateRange(ctx context.Context, begin, end string) (map[string]int64, error) {
	var results []dayCount
	err := s.db.WithContext(ctx).Table("orders").
		Select("DATE(order_time) AS date, COUNT(*) AS count").
		Where("DATE(order_time) BETWEEN ? AND ? AND status = 5", begin, end).
		Group("DATE(order_time)").Order("DATE(order_time) ASC").Scan(&results).Error
	if err != nil {
		return nil, err
	}
	m := make(map[string]int64, len(results))
	for _, r := range results {
		m[r.Date] = r.Count
	}
	return m, nil
}

// SalesRanking 销量排名项。
type SalesRanking struct {
	Name  string
	Total int64
}

func (s *Store) Top10ByDateRange(ctx context.Context, begin, end string) ([]SalesRanking, error) {
	var results []SalesRanking
	err := s.db.WithContext(ctx).Table("order_detail").
		Select("order_detail.name, SUM(order_detail.number) AS total").
		Joins("JOIN orders ON orders.id = order_detail.order_id").
		Where("orders.status = 5 AND DATE(orders.order_time) BETWEEN ? AND ?", begin, end).
		Group("order_detail.name").Order("total DESC").Limit(10).Scan(&results).Error
	return results, err
}

// === Chart queries ===

// HourAmount 按小时聚合金额。
type HourAmount struct {
	Hour   int
	Amount float64
}

// HourCount 按小时聚合单数。
type HourCount struct {
	Hour  int
	Count int64
}

func (s *Store) HourlyAmountByDate(ctx context.Context, date string) ([]HourAmount, error) {
	var results []HourAmount
	err := s.db.WithContext(ctx).Table("orders").
		Select("EXTRACT(HOUR FROM order_time)::int AS hour, COALESCE(SUM(amount), 0) AS amount").
		Where("DATE(order_time) = ? AND status = 5", date).
		Group("hour").Order("hour ASC").Scan(&results).Error
	return results, err
}

func (s *Store) HourlyCountByDate(ctx context.Context, date string) ([]HourCount, error) {
	var results []HourCount
	err := s.db.WithContext(ctx).Table("orders").
		Select("EXTRACT(HOUR FROM order_time)::int AS hour, COUNT(*) AS count").
		Where("DATE(order_time) = ? AND status = 5", date).
		Group("hour").Order("hour ASC").Scan(&results).Error
	return results, err
}

// PayMethodAmount 支付方式金额聚合。
type PayMethodAmount struct {
	PayMethod int
	Amount    float64
}

func (s *Store) PayMethodStatsByDate(ctx context.Context, date string) ([]PayMethodAmount, error) {
	var results []PayMethodAmount
	err := s.db.WithContext(ctx).Table("orders").
		Select("pay_method, COALESCE(SUM(amount), 0) AS amount").
		Where("DATE(order_time) = ? AND status = 5", date).
		Group("pay_method").Scan(&results).Error
	return results, err
}

func (s *Store) PayMethodStatsByDateRange(ctx context.Context, begin, end string) ([]PayMethodAmount, error) {
	var results []PayMethodAmount
	err := s.db.WithContext(ctx).Table("orders").
		Select("pay_method, COALESCE(SUM(amount), 0) AS amount").
		Where("DATE(order_time) BETWEEN ? AND ? AND status = 5", begin, end).
		Group("pay_method").Scan(&results).Error
	return results, err
}

func (s *Store) PaidAmountByDate(ctx context.Context, date string) (float64, error) {
	var total float64
	err := s.db.WithContext(ctx).Table("orders").
		Select("COALESCE(SUM(amount), 0)").
		Where("DATE(order_time) = ? AND status = 5", date).Scan(&total).Error
	return total, err
}

func (s *Store) UnpaidAmountByDate(ctx context.Context, date string) (float64, error) {
	var total float64
	err := s.db.WithContext(ctx).Table("orders").
		Select("COALESCE(SUM(amount), 0)").
		Where("DATE(order_time) = ? AND status != 5 AND status != 6", date).Scan(&total).Error
	return total, err
}

func (s *Store) PersonCountByDate(ctx context.Context, date string) (int64, error) {
	var count int64
	err := s.db.WithContext(ctx).Table("orders").
		Select("COUNT(DISTINCT user_id)").
		Where("DATE(order_time) = ?", date).Scan(&count).Error
	return count, err
}

// CategorySales 分类销售聚合。
type CategorySales struct {
	Name  string
	Value float64
	Count int64
}

func (s *Store) CategorySalesByDate(ctx context.Context, date string) ([]CategorySales, error) {
	var results []CategorySales
	err := s.db.WithContext(ctx).Table("order_detail").
		Select("order_detail.name, SUM(order_detail.amount) AS value, SUM(order_detail.number) AS count").
		Joins("JOIN orders ON orders.id = order_detail.order_id").
		Where("DATE(orders.order_time) = ? AND orders.status = 5", date).
		Group("order_detail.name").Order("value DESC").Scan(&results).Error
	return results, err
}

func (s *Store) CategorySalesByDateRange(ctx context.Context, begin, end string) ([]CategorySales, error) {
	var results []CategorySales
	err := s.db.WithContext(ctx).Table("order_detail").
		Select("order_detail.name, SUM(order_detail.amount) AS value, SUM(order_detail.number) AS count").
		Joins("JOIN orders ON orders.id = order_detail.order_id").
		Where("DATE(orders.order_time) BETWEEN ? AND ? AND orders.status = 5", begin, end).
		Group("order_detail.name").Order("value DESC").Scan(&results).Error
	return results, err
}

// DishSalesRanking 菜品销售排行。
type DishSalesRanking struct {
	Name  string
	Total float64
	Count int64
}

func (s *Store) DishRankingByDate(ctx context.Context, date string) ([]DishSalesRanking, error) {
	var results []DishSalesRanking
	err := s.db.WithContext(ctx).Table("order_detail").
		Select("order_detail.name, SUM(order_detail.amount) AS total, SUM(order_detail.number) AS count").
		Joins("JOIN orders ON orders.id = order_detail.order_id").
		Where("DATE(orders.order_time) = ? AND orders.status = 5", date).
		Group("order_detail.name").Order("total DESC").Limit(20).Scan(&results).Error
	return results, err
}

func (s *Store) DishRankingByDateRange(ctx context.Context, begin, end string) ([]DishSalesRanking, error) {
	var results []DishSalesRanking
	err := s.db.WithContext(ctx).Table("order_detail").
		Select("order_detail.name, SUM(order_detail.amount) AS total, SUM(order_detail.number) AS count").
		Joins("JOIN orders ON orders.id = order_detail.order_id").
		Where("DATE(orders.order_time) BETWEEN ? AND ? AND orders.status = 5", begin, end).
		Group("order_detail.name").Order("total DESC").Limit(20).Scan(&results).Error
	return results, err
}
