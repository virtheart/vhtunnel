package services

import (
	"errors"
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"
	"vhtunnel/pkg/utils"

	"gorm.io/gorm"
)

type RefundQuote struct {
	OrderNo            string     `json:"order_no"`
	OrderAmount        int        `json:"order_amount"`
	RefundableAmount   int        `json:"refundable_amount"`
	RequestedAmountCap int        `json:"requested_amount_cap"`
	MembershipStartAt  *time.Time `json:"membership_start_at"`
	MembershipEndAt    *time.Time `json:"membership_end_at"`
	TotalSeconds       int64      `json:"total_seconds"`
	RemainingSeconds   int64      `json:"remaining_seconds"`
	Reason             string     `json:"reason"`
}

type RefundService struct {
	orderService *OrderService
	alipay       *AlipayService
}

func NewRefundService() *RefundService {
	return &RefundService{orderService: NewOrderService(), alipay: NewAlipayService()}
}

func (s *RefundService) QuoteForUser(userID uint, orderNo string) (*RefundQuote, error) {
	order, err := s.orderService.GetOrderByNoForUser(userID, orderNo)
	if err != nil {
		return nil, err
	}
	if order.Status != models.OrderStatusPaid {
		return &RefundQuote{OrderNo: orderNo, Reason: "订单未支付，无法退款"}, nil
	}
	if order.MembershipStartAt == nil || order.MembershipEndAt == nil {
		return &RefundQuote{OrderNo: orderNo, Reason: "该订单未记录会员有效期，暂不支持退款"}, nil
	}

	var membership models.UserMembership
	if err := database.DB.Where("user_id = ?", userID).First(&membership).Error; err != nil {
		return nil, err
	}
	if membership.ExpireAt == nil || membership.ExpireAt.Unix() != order.MembershipEndAt.Unix() {
		return &RefundQuote{OrderNo: orderNo, Reason: "仅支持对当前生效的订单申请退款"}, nil
	}

	now := time.Now()
	total := order.MembershipEndAt.Sub(*order.MembershipStartAt)
	remaining := order.MembershipEndAt.Sub(now)
	if remaining <= 0 {
		return &RefundQuote{OrderNo: orderNo, OrderAmount: order.Amount, MembershipStartAt: order.MembershipStartAt, MembershipEndAt: order.MembershipEndAt, Reason: "订单会员有效期已过，无法退款"}, nil
	}
	if total <= 0 {
		return &RefundQuote{OrderNo: orderNo, OrderAmount: order.Amount, MembershipStartAt: order.MembershipStartAt, MembershipEndAt: order.MembershipEndAt, Reason: "订单会员周期异常，无法退款"}, nil
	}

	totalSeconds := int64(total / time.Second)
	remainingSeconds := int64(remaining / time.Second)
	if totalSeconds <= 0 || remainingSeconds <= 0 {
		return &RefundQuote{OrderNo: orderNo, OrderAmount: order.Amount, MembershipStartAt: order.MembershipStartAt, MembershipEndAt: order.MembershipEndAt, Reason: "订单会员周期异常，无法退款"}, nil
	}

	refundable := int((int64(order.Amount) * remainingSeconds) / totalSeconds)
	if refundable <= 0 {
		return &RefundQuote{OrderNo: orderNo, OrderAmount: order.Amount, MembershipStartAt: order.MembershipStartAt, MembershipEndAt: order.MembershipEndAt, TotalSeconds: totalSeconds, RemainingSeconds: remainingSeconds, Reason: "剩余时间不足，无法退款"}, nil
	}

	return &RefundQuote{
		OrderNo:            orderNo,
		OrderAmount:        order.Amount,
		RefundableAmount:   refundable,
		RequestedAmountCap: refundable,
		MembershipStartAt:  order.MembershipStartAt,
		MembershipEndAt:    order.MembershipEndAt,
		TotalSeconds:       totalSeconds,
		RemainingSeconds:   remainingSeconds,
	}, nil
}

func (s *RefundService) ApplyForUser(userID uint, orderNo string, reason string) (*models.RefundRequest, *RefundQuote, error) {
	quote, err := s.QuoteForUser(userID, orderNo)
	if err != nil {
		return nil, nil, err
	}
	if quote.RefundableAmount <= 0 {
		return nil, quote, errors.New(quote.Reason)
	}

	order, err := s.orderService.GetOrderByNoForUser(userID, orderNo)
	if err != nil {
		return nil, nil, err
	}

	var count int64
	database.DB.Model(&models.RefundRequest{}).
		Where("order_id = ? AND status IN ?", order.ID, []models.RefundStatus{
			models.RefundStatusPendingReview,
			models.RefundStatusApproved,
			models.RefundStatusProcessing,
			models.RefundStatusSucceeded,
		}).Count(&count)
	if count > 0 {
		return nil, quote, errors.New("该订单已存在退款申请")
	}

	req := &models.RefundRequest{
		RequestNo:       utils.NewID(),
		UserID:          userID,
		OrderID:         order.ID,
		RequestedAmount: quote.RefundableAmount,
		ApprovedAmount:  0,
		Reason:          reason,
		Status:          models.RefundStatusPendingReview,
		AlipayTradeNo:   order.TransactionID,
	}
	if err := database.DB.Create(req).Error; err != nil {
		return nil, quote, err
	}
	return req, quote, nil
}

func (s *RefundService) ListMyRefunds(userID uint) ([]models.RefundRequest, error) {
	var items []models.RefundRequest
	if err := database.DB.Preload("Order").Where("user_id = ?", userID).Order("id desc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

type AdminRefundListResult struct {
	Records []models.RefundRequest `json:"records"`
	Total   int64                  `json:"total"`
	Current int                    `json:"current"`
	Size    int                    `json:"size"`
}

func (s *RefundService) AdminList(current, size int, status string, orderNo string, username string) (*AdminRefundListResult, error) {
	if current <= 0 {
		current = 1
	}
	if size <= 0 {
		size = 10
	}

	db := database.DB.Model(&models.RefundRequest{}).
		Joins("LEFT JOIN vh_orders o ON o.id = vh_refund_requests.order_id").
		Joins("LEFT JOIN vh_users u ON u.id = vh_refund_requests.user_id")

	if status != "" {
		db = db.Where("vh_refund_requests.status = ?", status)
	}
	if orderNo != "" {
		db = db.Where("o.order_no = ?", orderNo)
	}
	if username != "" {
		db = db.Where("u.username = ?", username)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	var items []models.RefundRequest
	if err := db.Preload("Order").Preload("User").
		Order("vh_refund_requests.id desc").
		Offset((current - 1) * size).Limit(size).
		Find(&items).Error; err != nil {
		return nil, err
	}
	return &AdminRefundListResult{Records: items, Total: total, Current: current, Size: size}, nil
}

func (s *RefundService) AdminApprove(id uint, amount int, note string) (*models.RefundRequest, error) {
	var req models.RefundRequest
	if err := database.DB.Preload("Order").Where("id = ?", id).First(&req).Error; err != nil {
		return nil, err
	}
	if req.Status != models.RefundStatusPendingReview {
		return nil, gorm.ErrInvalidData
	}

	userID := req.UserID
	quote, err := s.QuoteForUser(userID, req.Order.OrderNo)
	if err != nil {
		return nil, err
	}
	if quote.RefundableAmount <= 0 {
		return nil, errors.New(quote.Reason)
	}

	finalAmount := quote.RefundableAmount
	if amount > 0 {
		if amount > quote.RefundableAmount {
			return nil, errors.New("同意退款金额超过当前可退上限")
		}
		finalAmount = amount
	}
	if finalAmount <= 0 {
		return nil, errors.New("可退金额为0")
	}

	outRequestNo := req.RequestNo
	if outRequestNo == "" {
		outRequestNo = utils.NewID()
	}

	if err := database.DB.Model(&models.RefundRequest{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":                models.RefundStatusProcessing,
		"approved_amount":       finalAmount,
		"admin_note":            note,
		"alipay_out_request_no": outRequestNo,
	}).Error; err != nil {
		return nil, err
	}

	tradeNo, _, refundErr := s.alipay.TradeRefund(req.Order.OrderNo, req.Order.TransactionID, finalAmount, outRequestNo, req.Reason)
	now := time.Now()
	if refundErr != nil {
		_ = database.DB.Model(&models.RefundRequest{}).Where("id = ?", id).Updates(map[string]interface{}{
			"status":     models.RefundStatusFailed,
			"error_msg":  refundErr.Error(),
			"updated_at": now,
		}).Error
		_ = database.DB.Where("id = ?", id).First(&req).Error
		return nil, refundErr
	}

	syncErr := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.RefundRequest{}).Where("id = ?", id).Updates(map[string]interface{}{
			"status":          models.RefundStatusSucceeded,
			"alipay_trade_no": tradeNo,
			"error_msg":       "",
			"updated_at":      now,
		}).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.Order{}).Where("id = ?", req.OrderID).Updates(map[string]interface{}{
			"membership_end_at": &now,
		}).Error; err != nil {
			return err
		}
		return tx.Model(&models.UserMembership{}).Where("user_id = ?", req.UserID).Updates(map[string]interface{}{
			"expire_at": &now,
		}).Error
	})
	if syncErr != nil {
		_ = database.DB.Model(&models.RefundRequest{}).Where("id = ?", id).Updates(map[string]interface{}{
			"error_msg":  "refund succeeded but membership sync failed: " + syncErr.Error(),
			"updated_at": now,
		}).Error
		return nil, syncErr
	}

	_ = database.DB.Preload("Order").Preload("User").Where("id = ?", id).First(&req).Error
	return &req, nil
}

func (s *RefundService) AdminReject(id uint, note string) (*models.RefundRequest, error) {
	var req models.RefundRequest
	if err := database.DB.Where("id = ?", id).First(&req).Error; err != nil {
		return nil, err
	}
	if req.Status != models.RefundStatusPendingReview {
		return nil, gorm.ErrInvalidData
	}
	if err := database.DB.Model(&models.RefundRequest{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":     models.RefundStatusRejected,
		"admin_note": note,
	}).Error; err != nil {
		return nil, err
	}
	_ = database.DB.Where("id = ?", id).First(&req).Error
	return &req, nil
}
