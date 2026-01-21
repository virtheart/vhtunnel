package services

import (
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"
	"vhtunnel/pkg/utils"
)

type OrderService struct{}

func NewOrderService() *OrderService {
	return &OrderService{}
}

func (s *OrderService) CreateOrder(userID uint, plan *models.MembershipPlan, paymentMethod string) (*models.Order, error) {
	order := &models.Order{
		OrderNo:       utils.NewID(),
		UserID:        userID,
		PlanID:        plan.ID,
		Amount:        plan.Price,
		Status:        models.OrderStatusPending,
		PaymentMethod: paymentMethod,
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

func (s *OrderService) ListUserOrders(userID uint) ([]models.Order, error) {
	var orders []models.Order
	if err := database.DB.Where("user_id = ?", userID).Order("id desc").Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (s *OrderService) MarkPaid(orderID uint, transactionID string) error {
	return database.DB.Model(&models.Order{}).
		Where("id = ? AND status = ?", orderID, models.OrderStatusPending).
		Updates(map[string]interface{}{
			"status":         models.OrderStatusPaid,
			"transaction_id": transactionID,
			"updated_at":     time.Now(),
		}).Error
}
