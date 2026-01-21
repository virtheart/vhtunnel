package handlers

import (
	"net/http"
	"strconv"
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	planService       *services.MembershipPlanService
	orderService      *services.OrderService
	membershipService *services.MembershipService
	alipay            *services.AlipayService
}

func NewOrderHandler() *OrderHandler {
	return &OrderHandler{
		planService:       services.NewMembershipPlanService(),
		orderService:      services.NewOrderService(),
		membershipService: services.NewMembershipService(),
		alipay:            services.NewAlipayService(),
	}
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req struct {
		PlanID        uint   `json:"plan_id"`
		PaymentMethod string `json:"payment_method"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	if req.PaymentMethod == "" {
		req.PaymentMethod = "alipay"
	}
	userID := c.GetUint("userID")
	plan, err := h.planService.GetPlan(req.PlanID)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusNotFound, 404, "plan not found")
		return
	}
	order, err := h.orderService.CreateOrder(userID, plan, req.PaymentMethod)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	payURL, err := h.alipay.BuildPagePayURL(order.OrderNo, order.Amount, "VHTunnel "+plan.Name+" "+time.Now().Format("2006-01-02"))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, gin.H{"order": order, "pay_url": payURL})
}

func (h *OrderHandler) Active(c *gin.Context) {
	userID := c.GetUint("userID")
	now := time.Now()

	_ = h.orderService.CloseExpiredOrders(now)
	order, err := h.orderService.GetLatestActivePendingOrder(userID, now)
	if err != nil {
		if err == database.ErrNotFound {
			response.Success(c, gin.H{"order": nil})
			return
		}
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	if err := h.trySyncOrder(order); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	order, _ = h.orderService.GetOrderByNoForUser(userID, order.OrderNo)

	var payURL string
	if order != nil && order.Status == models.OrderStatusPending && (order.ExpiresAt == nil || order.ExpiresAt.After(time.Now())) {
		plan, err := h.planService.GetPlan(order.PlanID)
		if err == nil {
			payURL, _ = h.alipay.BuildPagePayURL(order.OrderNo, order.Amount, "VHTunnel "+plan.Name+" "+time.Now().Format("2006-01-02"))
		}
	}
	response.Success(c, gin.H{"order": order, "pay_url": payURL})
}

func (h *OrderHandler) Status(c *gin.Context) {
	orderNo := c.Param("orderNo")
	userID := c.GetUint("userID")
	now := time.Now()

	_ = h.orderService.CloseExpiredOrders(now)
	order, err := h.orderService.GetOrderByNoForUser(userID, orderNo)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusNotFound, 404, "order not found")
		return
	}

	if err := h.trySyncOrder(order); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	order, _ = h.orderService.GetOrderByNoForUser(userID, orderNo)

	var payURL string
	if order != nil && order.Status == models.OrderStatusPending && (order.ExpiresAt == nil || order.ExpiresAt.After(time.Now())) {
		plan, err := h.planService.GetPlan(order.PlanID)
		if err == nil {
			payURL, _ = h.alipay.BuildPagePayURL(order.OrderNo, order.Amount, "VHTunnel "+plan.Name+" "+time.Now().Format("2006-01-02"))
		}
	}
	response.Success(c, gin.H{"order": order, "pay_url": payURL})
}

func (h *OrderHandler) trySyncOrder(order *models.Order) error {
	if order == nil || order.Status != models.OrderStatusPending {
		return nil
	}
	if order.ExpiresAt != nil && !order.ExpiresAt.After(time.Now()) {
		_ = h.orderService.CloseExpiredOrders(time.Now())
		return nil
	}
	tradeStatus, tradeNo, totalAmount, err := h.alipay.TradeQuery(order.OrderNo)
	if err != nil {
		return nil
	}
	if tradeStatus != "TRADE_SUCCESS" && tradeStatus != "TRADE_FINISHED" {
		return nil
	}
	amountCents, err := services.ParseAmountToCents(totalAmount)
	if err != nil {
		return nil
	}
	if amountCents != order.Amount {
		return nil
	}
	if err := h.orderService.MarkPaid(order.ID, tradeNo); err != nil {
		return err
	}
	plan, err := h.planService.GetPlan(order.PlanID)
	if err != nil {
		return nil
	}
	expireAt := time.Now().AddDate(0, 1, 0)
	_ = h.membershipService.SetMembership(order.UserID, plan.ID, &expireAt)
	return nil
}

func (h *OrderHandler) MyOrders(c *gin.Context) {
	userID := c.GetUint("userID")
	orders, err := h.orderService.ListUserOrders(userID)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, orders)
}

func (h *OrderHandler) AdminList(c *gin.Context) {
	currentStr := c.DefaultQuery("current", "1")
	sizeStr := c.DefaultQuery("size", "10")
	page, _ := strconv.Atoi(currentStr)
	size, _ := strconv.Atoi(sizeStr)

	orders, total, err := services.NewAdminOrderQueryService().List(page, size)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, gin.H{"records": orders, "total": total, "current": page, "size": size})
}
