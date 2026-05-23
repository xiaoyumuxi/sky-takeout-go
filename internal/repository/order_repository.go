package repository

import (
	"errors"
	"sky-takeout-go/internal/model"
	"time"

	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) Save(order *model.Orders) error {
	return r.db.Create(order).Error
}

func (r *OrderRepository) SaveOrderDetails(details []model.OrderDetail) error {
	if len(details) == 0 {
		return nil
	}
	return r.db.Create(&details).Error
}

func (r *OrderRepository) FindByID(id int64) (*model.Orders, error) {
	var order model.Orders

	err := r.db.Where("id = ?", id).First(&order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("订单不存在")
		}
		return nil, err
	}

	return &order, nil
}

func (r *OrderRepository) FindDetailByOrderID(orderID int64) ([]model.OrderDetail, error) {
	var details []model.OrderDetail

	if err := r.db.Where("order_id = ?", orderID).Order("id ASC").Find(&details).Error; err != nil {
		return nil, err
	}

	return details, nil
}

func (r *OrderRepository) FindByNumber(number string) (*model.Orders, error) {
	var order model.Orders

	err := r.db.Where("number = ?", number).First(&order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("订单不存在")
		}
		return nil, err
	}

	return &order, nil
}

func (r *OrderRepository) PageQuery(number, phone string, status int, beginTime, endTime string, page, pageSize int) ([]model.Orders, int64, error) {
	var orders []model.Orders
	var total int64

	db := r.db.Model(&model.Orders{})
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

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Offset(offset).
		Limit(pageSize).
		Order("order_time DESC").
		Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

func (r *OrderRepository) UserPageQuery(userID int64, status int, page, pageSize int) ([]model.Orders, int64, error) {
	var orders []model.Orders
	var total int64

	db := r.db.Model(&model.Orders{}).Where("user_id = ?", userID)
	if status > 0 {
		db = db.Where("status = ?", status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Offset(offset).
		Limit(pageSize).
		Order("order_time DESC").
		Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

func (r *OrderRepository) UpdateStatus(id int64, status int) error {
	return r.db.Model(&model.Orders{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *OrderRepository) UpdateStatusWithTime(id int64, status int, t time.Time) error {
	return r.db.Model(&model.Orders{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":        status,
			"checkout_time": t,
		}).Error
}

func (r *OrderRepository) ConfirmOrder(id int64) error {
	return r.db.Model(&model.Orders{}).
		Where("id = ? AND status = ?", id, 2).
		Update("status", 3).Error
}

func (r *OrderRepository) RejectOrder(id int64, rejectionReason string) error {
	now := time.Now()
	return r.db.Model(&model.Orders{}).
		Where("id = ? AND status = ?", id, 2).
		Updates(map[string]interface{}{
			"status":           6,
			"rejection_reason": rejectionReason,
			"cancel_time":      now,
		}).Error
}

func (r *OrderRepository) CancelOrder(id int64, cancelReason string) error {
	now := time.Now()
	return r.db.Model(&model.Orders{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":        6,
			"cancel_reason": cancelReason,
			"cancel_time":   now,
		}).Error
}

func (r *OrderRepository) DeliveryOrder(id int64) error {
	return r.db.Model(&model.Orders{}).
		Where("id = ? AND status = ?", id, 3).
		Update("status", 4).Error
}

func (r *OrderRepository) CompleteOrder(id int64) error {
	now := time.Now()
	return r.db.Model(&model.Orders{}).
		Where("id = ? AND status = ?", id, 4).
		Updates(map[string]interface{}{
			"status":        5,
			"delivery_time": now,
		}).Error
}

func (r *OrderRepository) CountByStatus(status int) (int64, error) {
	var count int64

	err := r.db.Model(&model.Orders{}).
		Where("status = ?", status).
		Count(&count).Error

	return count, err
}

func (r *OrderRepository) CountByStatuses(statuses []int) (map[int]int64, error) {
	type statusCount struct {
		Status int
		Count  int64
	}

	var results []statusCount
	err := r.db.Model(&model.Orders{}).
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

func (r *OrderRepository) FindByUserIDAndOrderID(userID, orderID int64) (*model.Orders, error) {
	var order model.Orders

	err := r.db.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("订单不存在")
		}
		return nil, err
	}

	return &order, nil
}

func (r *OrderRepository) ClearOrderDetails(orderID int64) error {
	return r.db.Where("order_id = ?", orderID).Delete(&model.OrderDetail{}).Error
}
