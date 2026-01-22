package handlers

import (
	"net/http"
	"vhtunnel/console/models"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	orderService *services.OrderService
	alipay       *services.AlipayService
}

func NewPaymentHandler() *PaymentHandler {
	return &PaymentHandler{
		orderService: services.NewOrderService(),
		alipay:       services.NewAlipayService(),
	}
}

func (h *PaymentHandler) AlipayNotify(c *gin.Context) {
	if err := c.Request.ParseForm(); err != nil {
		c.String(http.StatusBadRequest, "fail")
		return
	}
	orderNo, tradeNo, totalAmount, err := h.alipay.VerifyNotify(c.Request.PostForm)
	if err != nil {
		c.String(http.StatusOK, "fail")
		return
	}
	tradeStatus := c.Request.PostForm.Get("trade_status")
	if tradeStatus != "TRADE_SUCCESS" && tradeStatus != "TRADE_FINISHED" {
		c.String(http.StatusOK, "success")
		return
	}
	amountCents, err := services.ParseAmountToCents(totalAmount)
	if err != nil {
		c.String(http.StatusOK, "fail")
		return
	}

	order, err := h.orderService.GetOrderByNo(orderNo)
	if err != nil {
		c.String(http.StatusOK, "fail")
		return
	}
	if order.PaymentMethod != "alipay" {
		c.String(http.StatusOK, "fail")
		return
	}
	if order.Amount != amountCents {
		c.String(http.StatusOK, "fail")
		return
	}
	if order.Status == models.OrderStatusPending {
		if err := h.orderService.MarkPaid(order.ID, tradeNo); err != nil {
			c.String(http.StatusOK, "fail")
			return
		}
	} else if order.Status != models.OrderStatusPaid {
		c.String(http.StatusOK, "fail")
		return
	}
	if err := h.orderService.ApplyMembershipForPaidOrder(order.ID); err != nil {
		c.String(http.StatusOK, "fail")
		return
	}

	c.String(http.StatusOK, "success")
}

type PaymentConfigHandler struct {
	service *services.PaymentConfigService
}

func NewPaymentConfigHandler() *PaymentConfigHandler {
	return &PaymentConfigHandler{service: services.NewPaymentConfigService()}
}

func (h *PaymentConfigHandler) List(c *gin.Context) {
	items, err := h.service.ListAll()
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, items)
}

func (h *PaymentConfigHandler) Upsert(c *gin.Context) {
	var req struct {
		Provider   string `json:"provider"`
		ConfigJSON string `json:"config_json"`
		IsEnabled  bool   `json:"is_enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	if err := h.service.Upsert(req.Provider, req.ConfigJSON, req.IsEnabled); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, gin.H{"message": "ok"})
}
