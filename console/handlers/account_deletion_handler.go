package handlers

import (
	"net/http"
	"strconv"

	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type AccountDeletionHandler struct {
	service *services.AccountDeletionService
}

func NewAccountDeletionHandler() *AccountDeletionHandler {
	return &AccountDeletionHandler{
		service: services.NewAccountDeletionService(),
	}
}

func (h *AccountDeletionHandler) GetMy(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "unauthorized")
		return
	}
	record, err := h.service.GetLatestByUserID(userID.(uint))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, record)
}

func (h *AccountDeletionHandler) Submit(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "unauthorized")
		return
	}

	var req services.SubmitAccountDeletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	record, err := h.service.Submit(userID.(uint), req)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, record)
}

func (h *AccountDeletionHandler) Revoke(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "unauthorized")
		return
	}
	record, err := h.service.RevokeByUser(userID.(uint))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, record)
}

func (h *AccountDeletionHandler) AdminList(c *gin.Context) {
	pageStr := c.Query("current")
	if pageStr == "" {
		pageStr = c.DefaultQuery("page", "1")
	}
	sizeStr := c.Query("size")
	if sizeStr == "" {
		sizeStr = c.DefaultQuery("page_size", "10")
	}
	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(sizeStr)
	status := c.Query("status")

	records, total, err := h.service.AdminList(page, pageSize, status)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, gin.H{
		"records": records,
		"total":   total,
		"current": page,
		"size":    pageSize,
	})
}

func (h *AccountDeletionHandler) AdminApprove(c *gin.Context) {
	adminID, exists := c.Get("userID")
	if !exists {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "unauthorized")
		return
	}
	adminName, _ := c.Get("username")
	adminNameStr, _ := adminName.(string)

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid id")
		return
	}

	var req services.AccountDeletionAdminDecisionRequest
	_ = c.ShouldBindJSON(&req)

	record, err := h.service.AdminApprove(uint(id), adminID.(uint), adminNameStr, req.Note)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, record)
}

func (h *AccountDeletionHandler) AdminReject(c *gin.Context) {
	adminID, exists := c.Get("userID")
	if !exists {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "unauthorized")
		return
	}
	adminName, _ := c.Get("username")
	adminNameStr, _ := adminName.(string)

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid id")
		return
	}

	var req services.AccountDeletionAdminRejectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	record, err := h.service.AdminReject(uint(id), adminID.(uint), adminNameStr, req.Reason)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, record)
}
