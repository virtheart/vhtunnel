package handlers

import (
	"net/http"
	"strconv"
	"time"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	planService  *services.MembershipPlanService
	orderService *services.OrderService
	alipay       *services.AlipayService
}

func NewOrderHandler() *OrderHandler {
	return &OrderHandler{
		planService:  services.NewMembershipPlanService(),
		orderService: services.NewOrderService(),
		alipay:       services.NewAlipayService(),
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
