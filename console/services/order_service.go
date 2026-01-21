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
