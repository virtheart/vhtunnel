package services

import (
	"time"
)

type OrderMonitor struct {
	orderService *OrderService
	alipay       *AlipayService
}

func NewOrderMonitor() *OrderMonitor {
	return &OrderMonitor{
		orderService: NewOrderService(),
		alipay:       NewAlipayService(),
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
				_ = m.orderService.ApplyMembershipForPaidOrder(order.ID)
			}
		}
	}()
}
