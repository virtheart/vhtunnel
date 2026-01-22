package services

import (
	"testing"
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"
)

func TestApplyMembershipForPaidOrder_ExtendsFromExistingExpireAt(t *testing.T) {
	setupTestDB()

	now := time.Now().Truncate(time.Second)
	plan := models.MembershipPlan{
		Name:                 "VIP",
		Price:                9900,
		DurationDays:         30,
		MaxTunnels:           30,
		MaxTotalConcurrency:  1500,
		MaxTunnelConcurrency: 1500,
		IsDefault:            false,
	}
	if err := database.DB.Create(&plan).Error; err != nil {
		t.Fatalf("create plan: %v", err)
	}

	user := models.User{Username: "u1", Password: "x", Email: "u1@example.com", Type: models.UserTypeUser, Status: models.UserStatusActive}
	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	existingExpire := now.Add(10 * 24 * time.Hour)
	membership := models.UserMembership{UserID: user.ID, PlanID: plan.ID, ExpireAt: &existingExpire}
	if err := database.DB.Create(&membership).Error; err != nil {
		t.Fatalf("create membership: %v", err)
	}

	paidAt := now
	order := models.Order{
		OrderNo:       "o1",
		UserID:        user.ID,
		PlanID:        plan.ID,
		Amount:        plan.Price,
		Status:        models.OrderStatusPaid,
		PaymentMethod: "alipay",
		TransactionID: "t1",
		PaidAt:        &paidAt,
	}
	if err := database.DB.Create(&order).Error; err != nil {
		t.Fatalf("create order: %v", err)
	}

	svc := NewOrderService()
	if err := svc.ApplyMembershipForPaidOrder(order.ID); err != nil {
		t.Fatalf("apply membership: %v", err)
	}

	var gotOrder models.Order
	if err := database.DB.Where("id = ?", order.ID).First(&gotOrder).Error; err != nil {
		t.Fatalf("load order: %v", err)
	}
	if gotOrder.MembershipStartAt == nil || gotOrder.MembershipEndAt == nil {
		t.Fatalf("membership period not set on order")
	}
	if gotOrder.MembershipStartAt.Unix() != existingExpire.Unix() {
		t.Fatalf("start expected %v got %v", existingExpire, *gotOrder.MembershipStartAt)
	}
	expectedEnd := existingExpire.Add(30 * 24 * time.Hour)
	if gotOrder.MembershipEndAt.Unix() != expectedEnd.Unix() {
		t.Fatalf("end expected %v got %v", expectedEnd, *gotOrder.MembershipEndAt)
	}

	var gotMembership models.UserMembership
	if err := database.DB.Where("user_id = ?", user.ID).First(&gotMembership).Error; err != nil {
		t.Fatalf("load membership: %v", err)
	}
	if gotMembership.ExpireAt == nil {
		t.Fatalf("membership expire_at nil")
	}
	if gotMembership.ExpireAt.Unix() != expectedEnd.Unix() {
		t.Fatalf("membership expire expected %v got %v", expectedEnd, *gotMembership.ExpireAt)
	}
}

func TestRefundQuote_UsesRemainingRatio(t *testing.T) {
	setupTestDB()

	now := time.Now().Truncate(time.Second)
	plan := models.MembershipPlan{Name: "VIP", Price: 9900, DurationDays: 30, MaxTunnels: 30, MaxTotalConcurrency: 1500, MaxTunnelConcurrency: 1500}
	if err := database.DB.Create(&plan).Error; err != nil {
		t.Fatalf("create plan: %v", err)
	}
	user := models.User{Username: "u2", Password: "x", Email: "u2@example.com", Type: models.UserTypeUser, Status: models.UserStatusActive}
	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	start := now.Add(-1500 * time.Second)
	end := start.Add(3000 * time.Second)
	paidAt := start
	order := models.Order{
		OrderNo:            "o2",
		UserID:             user.ID,
		PlanID:             plan.ID,
		Amount:             10000,
		Status:             models.OrderStatusPaid,
		PaymentMethod:      "alipay",
		TransactionID:      "t2",
		PaidAt:             &paidAt,
		MembershipStartAt:  &start,
		MembershipEndAt:    &end,
		DurationDaysSnapshot: 30,
	}
	if err := database.DB.Create(&order).Error; err != nil {
		t.Fatalf("create order: %v", err)
	}

	membership := models.UserMembership{UserID: user.ID, PlanID: plan.ID, ExpireAt: &end}
	if err := database.DB.Create(&membership).Error; err != nil {
		t.Fatalf("create membership: %v", err)
	}

	svc := NewRefundService()
	q, err := svc.QuoteForUser(user.ID, order.OrderNo)
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	if q.RefundableAmount <= 0 {
		t.Fatalf("expected refundable > 0, got %d reason=%s", q.RefundableAmount, q.Reason)
	}
	expected := int((int64(order.Amount) * q.RemainingSeconds) / q.TotalSeconds)
	if q.RefundableAmount != expected {
		t.Fatalf("expected refundable %d got %d (total=%d remaining=%d)", expected, q.RefundableAmount, q.TotalSeconds, q.RemainingSeconds)
	}
}
