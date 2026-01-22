package services

import (
	"testing"
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"github.com/stretchr/testify/assert"
)

func TestOrderService_CreateOrder(t *testing.T) {
	setupTestDB()
	s := NewOrderService()

	// Setup data
	plan := &models.MembershipPlan{
		Name:  "Test Plan",
		Price: 100,
	}
	database.DB.Create(plan)

	userID := uint(1)

	t.Run("Create New Order", func(t *testing.T) {
		order, err := s.CreateOrder(userID, plan, "alipay")
		assert.NoError(t, err)
		assert.NotNil(t, order)
		assert.Equal(t, userID, order.UserID)
		assert.Equal(t, plan.ID, order.PlanID)
		assert.Equal(t, 100, order.Amount)
		assert.Equal(t, models.OrderStatusPending, order.Status)
	})

	t.Run("Return Existing Pending Order", func(t *testing.T) {
		// First creation
		order1, _ := s.CreateOrder(userID, plan, "alipay")

		// Second creation (should return same order)
		order2, err := s.CreateOrder(userID, plan, "alipay")
		assert.NoError(t, err)
		assert.Equal(t, order1.ID, order2.ID)
		assert.Equal(t, order1.OrderNo, order2.OrderNo)
	})
}

func TestOrderService_MarkPaid(t *testing.T) {
	setupTestDB()
	s := NewOrderService()

	// Create a pending order
	order := &models.Order{
		OrderNo:       "TEST123456",
		UserID:        1,
		PlanID:        1,
		Amount:        100,
		Status:        models.OrderStatusPending,
		PaymentMethod: "alipay",
	}
	database.DB.Create(order)

	t.Run("Mark Paid Success", func(t *testing.T) {
		err := s.MarkPaid(order.ID, "TRANS_123")
		assert.NoError(t, err)

		var updatedOrder models.Order
		database.DB.First(&updatedOrder, order.ID)
		assert.Equal(t, models.OrderStatusPaid, updatedOrder.Status)
		assert.Equal(t, "TRANS_123", updatedOrder.TransactionID)
		assert.NotNil(t, updatedOrder.PaidAt)
	})
}

func TestOrderService_CloseExpiredOrders(t *testing.T) {
	setupTestDB()
	s := NewOrderService()
	now := time.Now()

	// Create expired order
	expiredTime := now.Add(-20 * time.Minute)
	expiredOrder := &models.Order{
		OrderNo:   "EXPIRED_001",
		Status:    models.OrderStatusPending,
		ExpiresAt: &expiredTime,
	}
	database.DB.Create(expiredOrder)

	// Create valid order
	validTime := now.Add(10 * time.Minute)
	validOrder := &models.Order{
		OrderNo:   "VALID_001",
		Status:    models.OrderStatusPending,
		ExpiresAt: &validTime,
	}
	database.DB.Create(validOrder)

	t.Run("Close Expired", func(t *testing.T) {
		err := s.CloseExpiredOrders(now)
		assert.NoError(t, err)

		var o1 models.Order
		database.DB.First(&o1, expiredOrder.ID)
		assert.Equal(t, models.OrderStatusClosed, o1.Status)

		var o2 models.Order
		database.DB.First(&o2, validOrder.ID)
		assert.Equal(t, models.OrderStatusPending, o2.Status)
	})
}
