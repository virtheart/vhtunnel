package services

import (
	"time"
)

type OrderMonitor struct {
	orderService      *OrderService
	membershipService *MembershipService
	planService       *MembershipPlanService
	alipay            *AlipayService
}

func NewOrderMonitor() *OrderMonitor {
	return &OrderMonitor{
		orderService:      NewOrderService(),
		membershipService: NewMembershipService(),
		planService:       NewMembershipPlanService(),
		alipay:            NewAlipayService(),
	}
}

func (m *OrderMonitor) Start() {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			now := time.Now()
			_ = m.orderService.CloseExpiredOrders(now)

			orders, err := m.orderService.ListActivePendingOrders(50, now)
			if err != nil {
				continue
			}
			for i := range orders {
				order := orders[i]
				if order.PaymentMethod != "alipay" {
					continue
				}
				tradeStatus, tradeNo, totalAmount, err := m.alipay.TradeQuery(order.OrderNo)
				if err != nil {
					continue
				}
				if tradeStatus != "TRADE_SUCCESS" && tradeStatus != "TRADE_FINISHED" {
					continue
				}
				amountCents, err := ParseAmountToCents(totalAmount)
				if err != nil {
					continue
				}
				if amountCents != order.Amount {
					continue
				}
				if err := m.orderService.MarkPaid(order.ID, tradeNo); err != nil {
					continue
				}
				plan, err := m.planService.GetPlan(order.PlanID)
				if err != nil {
					continue
				}
				expireAt := time.Now().AddDate(0, 1, 0)
				_ = m.membershipService.SetMembership(order.UserID, plan.ID, &expireAt)
			}
		}
	}()
}
