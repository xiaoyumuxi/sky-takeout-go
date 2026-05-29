package order

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// Store 封装订单与订单明细的数据访问。
type Store struct {
	db *gorm.DB
}

// NewStore 创建订单 Store。
func NewStore(db *gorm.DB) *Store { return &Store{db: db} }

var errNotFound = errors.New("订单不存在")

// CreateWithDetailsAndClearCart 在单个事务内完成下单：
// 写订单、写订单明细、清空该用户购物车。任一步失败则整体回滚，避免脏数据。
func (s *Store) CreateWithDetailsAndClearCart(ctx context.Context, o *Order, details []Detail, userID int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(o).Error; err != nil {
			return err
		}

		for i := range details {
			details[i].OrderID = o.ID
		}
		if len(details) > 0 {
			if err := tx.Create(&details).Error; err != nil {
				return err
			}
		}

		// 直接按表名清空购物车，避免跨包依赖。
		if err := tx.Exec("DELETE FROM shopping_cart WHERE user_id = ?", userID).Error; err != nil {
			return err
		}
		return nil
	})
}

func (s *Store) FindByID(ctx context.Context, id int64) (*Order, error) {
	var o Order
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (s *Store) FindByNumber(ctx context.Context, number string) (*Order, error) {
	var o Order
	err := s.db.WithContext(ctx).Where("number = ?", number).First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (s *Store) FindByUserIDAndOrderID(ctx context.Context, userID, orderID int64) (*Order, error) {
	var o Order
	err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", orderID, userID).First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (s *Store) FindDetailsByOrderID(ctx context.Context, orderID int64) ([]Detail, error) {
	var details []Detail
	if err := s.db.WithContext(ctx).Where("order_id = ?", orderID).Order("id ASC").Find(&details).Error; err != nil {
		return nil, err
	}
	return details, nil
}

func (s *Store) PageQuery(ctx context.Context, number, phone string, status int, beginTime, endTime string, page, pageSize int) ([]Order, int64, error) {
	db := s.db.WithContext(ctx).Model(&Order{})
	if number != "" {
		db = db.Where("number LIKE ?", "%"+number+"%")
	}
	if phone != "" {
		db = db.Where("phone LIKE ?", "%"+phone+"%")
	}
	if status > 0 {
		db = db.Where("status = ?", status)
	}
	if beginTime != "" {
		db = db.Where("order_time >= ?", beginTime)
	}
	if endTime != "" {
		db = db.Where("order_time <= ?", endTime)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var orders []Order
	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("order_time DESC").Find(&orders).Error; err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

func (s *Store) UserPageQuery(ctx context.Context, userID int64, status, page, pageSize int) ([]Order, int64, error) {
	db := s.db.WithContext(ctx).Model(&Order{}).Where("user_id = ?", userID)
	if status > 0 {
		db = db.Where("status = ?", status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var orders []Order
	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("order_time DESC").Find(&orders).Error; err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

func (s *Store) UpdateStatusWithTime(ctx context.Context, id int64, status int, t time.Time) error {
	return s.db.WithContext(ctx).Model(&Order{}).
		Where("id = ?", id).
		Updates(map[string]any{"status": status, "checkout_time": t}).Error
}

func (s *Store) Confirm(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Model(&Order{}).
		Where("id = ? AND status = ?", id, 2).Update("status", 3).Error
}

func (s *Store) Reject(ctx context.Context, id int64, rejectionReason string) error {
	return s.db.WithContext(ctx).Model(&Order{}).
		Where("id = ? AND status = ?", id, 2).
		Updates(map[string]any{
			"status":           6,
			"rejection_reason": rejectionReason,
			"cancel_time":      time.Now(),
		}).Error
}

func (s *Store) Cancel(ctx context.Context, id int64, cancelReason string) error {
	return s.db.WithContext(ctx).Model(&Order{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        6,
			"cancel_reason": cancelReason,
			"cancel_time":   time.Now(),
		}).Error
}

func (s *Store) Delivery(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Model(&Order{}).
		Where("id = ? AND status = ?", id, 3).Update("status", 4).Error
}

func (s *Store) Complete(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Model(&Order{}).
		Where("id = ? AND status = ?", id, 4).
		Updates(map[string]any{"status": 5, "delivery_time": time.Now()}).Error
}

func (s *Store) CountByStatuses(ctx context.Context, statuses []int) (map[int]int64, error) {
	type statusCount struct {
		Status int
		Count  int64
	}
	var results []statusCount
	err := s.db.WithContext(ctx).Model(&Order{}).
		Select("status, COUNT(*) as count").
		Where("status IN ?", statuses).
		Group("status").
		Find(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[int]int64, len(results))
	for _, r := range results {
		counts[r.Status] = r.Count
	}
	return counts, nil
}
