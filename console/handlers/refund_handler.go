package handlers

import (
	"net/http"
	"strconv"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type RefundHandler struct {
	service *services.RefundService
}

func NewRefundHandler() *RefundHandler {
	return &RefundHandler{service: services.NewRefundService()}
}

func (h *RefundHandler) Quote(c *gin.Context) {
	userID := c.GetUint("userID")
	orderNo := c.Query("order_no")
	if orderNo == "" {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "order_no required")
		return
	}
	quote, err := h.service.QuoteForUser(userID, orderNo)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, quote)
}

func (h *RefundHandler) Apply(c *gin.Context) {
	userID := c.GetUint("userID")
	var req struct {
		OrderNo string `json:"order_no" binding:"required"`
		Reason  string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	refundReq, quote, err := h.service.ApplyForUser(userID, req.OrderNo, req.Reason)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, gin.H{"refund": refundReq, "quote": quote})
}

func (h *RefundHandler) MyRefunds(c *gin.Context) {
	userID := c.GetUint("userID")
	items, err := h.service.ListMyRefunds(userID)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, items)
}

type AdminRefundHandler struct {
	service *services.RefundService
}

func NewAdminRefundHandler() *AdminRefundHandler {
	return &AdminRefundHandler{service: services.NewRefundService()}
}

func (h *AdminRefundHandler) List(c *gin.Context) {
	currentStr := c.DefaultQuery("current", "1")
	sizeStr := c.DefaultQuery("size", "10")
	current, _ := strconv.Atoi(currentStr)
	size, _ := strconv.Atoi(sizeStr)
	status := c.Query("status")
	orderNo := c.Query("order_no")
	username := c.Query("username")

	res, err := h.service.AdminList(current, size, status, orderNo, username)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *AdminRefundHandler) Approve(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid id")
		return
	}
	var req struct {
		Amount int    `json:"amount"`
		Note   string `json:"note"`
	}
	_ = c.ShouldBindJSON(&req)

	item, err := h.service.AdminApprove(uint(id), req.Amount, req.Note)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, item)
}

func (h *AdminRefundHandler) Reject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid id")
		return
	}
	var req struct {
		Note string `json:"note" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	item, err := h.service.AdminReject(uint(id), req.Note)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, item)
}
