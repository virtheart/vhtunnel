package services

import (
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"
	"vhtunnel/pkg/utils"

	"gorm.io/gorm"
)

type OrderService struct{}

func NewOrderService() *OrderService {
	return &OrderService{}
}

func (s *OrderService) CreateOrder(userID uint, plan *models.MembershipPlan, paymentMethod string) (*models.Order, error) {
	now := time.Now()

	if plan.Price <= 0 {
		return nil, gorm.ErrInvalidData
	}

	if err := s.CloseExpiredOrders(now); err != nil {
		return nil, err
	}

	existing, err := s.GetActivePendingOrder(userID, plan.ID, paymentMethod, now)
	if err != nil {
		if err == database.ErrNotFound {
			return s.createNewOrder(userID, plan, paymentMethod, now)
		}
		return nil, err
	}
	return existing, nil
}

func (s *OrderService) createNewOrder(userID uint, plan *models.MembershipPlan, paymentMethod string, now time.Time) (*models.Order, error) {
	expiresAt := now.Add(15 * time.Minute)
	order := &models.Order{
		OrderNo:       utils.NewID(),
		UserID:        userID,
		PlanID:        plan.ID,
		Amount:        plan.Price,
		Status:        models.OrderStatusPending,
		PaymentMethod: paymentMethod,
		ExpiresAt:     &expiresAt,
	}
	if err := database.DB.Create(order).Error; err != nil {
		return nil, err
	}
	return order, nil
}

func (s *OrderService) GetOrderByNo(orderNo string) (*models.Order, error) {
	var order models.Order
	if err := database.DB.Where("order_no = ?", orderNo).First(&order).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *OrderService) GetOrderByNoForUser(userID uint, orderNo string) (*models.Order, error) {
	var order models.Order
	if err := database.DB.Where("order_no = ? AND user_id = ?", orderNo, userID).First(&order).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *OrderService) GetActivePendingOrder(userID uint, planID uint, paymentMethod string, now time.Time) (*models.Order, error) {
	var order models.Order
	q := database.DB.Where(
		"user_id = ? AND plan_id = ? AND payment_method = ? AND status = ? AND (expires_at IS NULL OR expires_at > ?)",
		userID,
		planID,
		paymentMethod,
		models.OrderStatusPending,
		now,
	).Order("id desc")
	if err := q.First(&order).Error; err != nil {
		return nil, err
	}
	if s.isOrderExpired(&order, now) {
		_ = s.CloseExpiredOrders(now)
		return nil, database.ErrNotFound
	}
	return &order, nil
}

func (s *OrderService) GetLatestActivePendingOrder(userID uint, now time.Time) (*models.Order, error) {
	var order models.Order
	q := database.DB.Where(
		"user_id = ? AND status = ? AND (expires_at IS NULL OR expires_at > ?)",
		userID,
		models.OrderStatusPending,
		now,
	).Order("id desc")
	if err := q.First(&order).Error; err != nil {
		return nil, err
	}
	if s.isOrderExpired(&order, now) {
		_ = s.CloseExpiredOrders(now)
		return nil, database.ErrNotFound
	}
	return &order, nil
}

func (s *OrderService) ListUserOrders(userID uint) ([]models.Order, error) {
	var orders []models.Order
	if err := database.DB.Where("user_id = ?", userID).Order("id desc").Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (s *OrderService) MarkPaid(orderID uint, transactionID string) error {
	now := time.Now()
	r := database.DB.Model(&models.Order{}).
		Where("id = ? AND status = ?", orderID, models.OrderStatusPending).
		Updates(map[string]interface{}{
			"status":         models.OrderStatusPaid,
			"transaction_id": transactionID,
			"paid_at":        &now,
			"updated_at":     now,
		})
	if r.Error != nil {
		return r.Error
	}
	return nil
}

func (s *OrderService) CloseExpiredOrders(now time.Time) error {
	expiredCutoff := now.Add(-15 * time.Minute)
	return database.DB.Model(&models.Order{}).
		Where("status = ? AND ((expires_at IS NOT NULL AND expires_at <= ?) OR (expires_at IS NULL AND created_at <= ?))",
			models.OrderStatusPending,
			now,
			expiredCutoff,
		).
		Updates(map[string]interface{}{
			"status":     models.OrderStatusClosed,
			"updated_at": now,
		}).Error
}

func (s *OrderService) ListActivePendingOrders(limit int, now time.Time) ([]models.Order, error) {
	var orders []models.Order
	expiredCutoff := now.Add(-15 * time.Minute)
	q := database.DB.Where(
		"status = ? AND ((expires_at IS NOT NULL AND expires_at > ?) OR (expires_at IS NULL AND created_at > ?))",
		models.OrderStatusPending,
		now,
		expiredCutoff,
	).Order("id desc").Limit(limit)
	if err := q.Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (s *OrderService) isOrderExpired(order *models.Order, now time.Time) bool {
	if order.Status != models.OrderStatusPending {
		return false
	}
	if order.ExpiresAt != nil {
		return !order.ExpiresAt.After(now)
	}
	return !order.CreatedAt.After(now.Add(-15 * time.Minute))
}

// OrderStats 订单统计
type OrderStats struct {
	Total          int64   `json:"total"`
	Paid           int64   `json:"paid"`
	Pending        int64   `json:"pending"`
	ConversionRate float64 `json:"conversion_rate"`
	RevenueToday   int64   `json:"revenue_today"`
	RevenueGrowth  float64 `json:"revenue_growth"` // 较昨日增长率
}

// GetOrderStats 获取订单统计
func (s *OrderService) GetOrderStats() (*OrderStats, error) {
	var stats OrderStats
	db := database.DB.Model(&models.Order{})

	// 1. 基础计数
	if err := db.Count(&stats.Total).Error; err != nil {
		return nil, err
	}
	if err := db.Where("status = ?", models.OrderStatusPaid).Count(&stats.Paid).Error; err != nil {
		return nil, err
	}
	if err := db.Where("status = ?", models.OrderStatusPending).Count(&stats.Pending).Error; err != nil {
		return nil, err
	}

	if stats.Total > 0 {
		stats.ConversionRate = float64(stats.Paid) / float64(stats.Total) * 100
	}

	// 2. 今日营收 & 增长率
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	yesterdayStart := todayStart.Add(-24 * time.Hour)

	// 今日营收
	var todayRevenue int64
	if err := db.Where("status = ? AND paid_at >= ?", models.OrderStatusPaid, todayStart).
		Select("COALESCE(SUM(amount), 0)").Scan(&todayRevenue).Error; err != nil {
		return nil, err
	}
	stats.RevenueToday = todayRevenue

	// 昨日营收
	var yesterdayRevenue int64
	if err := db.Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, yesterdayStart, todayStart).
		Select("COALESCE(SUM(amount), 0)").Scan(&yesterdayRevenue).Error; err != nil {
		return nil, err
	}

	if yesterdayRevenue > 0 {
		stats.RevenueGrowth = float64(todayRevenue-yesterdayRevenue) / float64(yesterdayRevenue) * 100
	} else if todayRevenue > 0 {
		stats.RevenueGrowth = 100
	}

	return &stats, nil
}

// RevenueTrendItem 营收趋势项
type RevenueTrendItem struct {
	Date   string `json:"date"`
	Amount int64  `json:"amount"`
}

// GetRevenueTrend 获取营收趋势 (最近N天)
func (s *OrderService) GetRevenueTrend(days int) ([]RevenueTrendItem, error) {
	startTime := time.Now().AddDate(0, 0, -days)
	var items []RevenueTrendItem

	// MySQL DATE_FORMAT
	err := database.DB.Model(&models.Order{}).
		Select("DATE_FORMAT(paid_at, '%Y-%m-%d') as date, SUM(amount) as amount").
		Where("status = ? AND paid_at >= ?", models.OrderStatusPaid, startTime).
		Group("date").
		Order("date asc").
		Scan(&items).Error
	
	// 补全缺失日期 (可选优化)
	return items, err
}

// PlanDistributionItem 套餐分布项
type PlanDistributionItem struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// GetPlanDistribution 获取有效套餐分布
func (s *OrderService) GetPlanDistribution() ([]PlanDistributionItem, error) {
	var items []PlanDistributionItem
	now := time.Now()

	// 统计 active memberships
	err := database.DB.Table("vh_user_memberships um").
		Select("p.name, COUNT(um.id) as count").
		Joins("LEFT JOIN vh_membership_plans p ON p.id = um.plan_id").
		Where("um.expire_at > ? OR um.expire_at IS NULL", now).
		Group("p.name").
		Scan(&items).Error

	return items, err
}
