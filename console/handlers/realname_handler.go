package handlers

import (
	"net/http"
	"strconv"
	"vhtunnel/console/models"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type RealnameHandler struct {
	service *services.RealnameService
}

func NewRealnameHandler() *RealnameHandler {
	return &RealnameHandler{
		service: services.NewRealnameService(),
	}
}

// GetMe 获取当前用户的实名认证信息
// @Summary 获取当前用户的实名认证信息
// @Tags Realname
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=models.UserRealname}
// @Router /realname/me [get]
func (h *RealnameHandler) GetMe(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "unauthorized")
		return
	}
	record, err := h.service.GetByUserID(userID.(uint))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, record)
}

// SubmitPersonal 提交个人实名认证
// @Summary 提交个人实名认证
// @Tags Realname
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body services.SubmitPersonalRealnameRequest true "个人实名认证信息"
// @Success 200 {object} response.Response{data=models.UserRealname}
// @Router /realname/submit/personal [post]
func (h *RealnameHandler) SubmitPersonal(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "unauthorized")
		return
	}
	username, _ := c.Get("username")

	var req services.SubmitPersonalRealnameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	meta := services.RealnameOpMeta{
		OperatorType: models.RealnameOperatorTypeUser,
		OperatorID:   uintPtr(userID.(uint)),
		OperatorName: toString(username),
		IP:           c.ClientIP(),
		UserAgent:    c.GetHeader("User-Agent"),
		RequestID:    c.GetHeader("X-Request-ID"),
	}
	record, err := h.service.SubmitPersonal(userID.(uint), req, meta)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, record)
}

// SubmitCompany 提交企业实名认证
// @Summary 提交企业实名认证
// @Tags Realname
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body services.SubmitCompanyRealnameRequest true "企业实名认证信息"
// @Success 200 {object} response.Response{data=models.UserRealname}
// @Router /realname/submit/company [post]
func (h *RealnameHandler) SubmitCompany(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "unauthorized")
		return
	}
	username, _ := c.Get("username")

	var req services.SubmitCompanyRealnameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	meta := services.RealnameOpMeta{
		OperatorType: models.RealnameOperatorTypeUser,
		OperatorID:   uintPtr(userID.(uint)),
		OperatorName: toString(username),
		IP:           c.ClientIP(),
		UserAgent:    c.GetHeader("User-Agent"),
		RequestID:    c.GetHeader("X-Request-ID"),
	}
	record, err := h.service.SubmitCompany(userID.(uint), req, meta)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, record)
}

// AdminList 获取实名认证列表(管理员)
// @Summary 获取实名认证列表(管理员)
// @Tags AdminRealname
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param current query int false "页码" default(1)
// @Param size query int false "每页数量" default(10)
// @Param status query string false "状态"
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Router /admin/realnames [get]
func (h *RealnameHandler) AdminList(c *gin.Context) {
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

	records, total, err := h.service.ListRealnames(page, pageSize, status)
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

type RejectRealnameRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// AdminApprove 审核通过实名认证
// @Summary 审核通过实名认证
// @Tags AdminRealname
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "实名认证ID"
// @Success 200 {object} response.Response{data=models.UserRealname}
// @Router /admin/realnames/{id}/approve [post]
func (h *RealnameHandler) AdminApprove(c *gin.Context) {
	adminID, exists := c.Get("userID")
	if !exists {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "unauthorized")
		return
	}
	adminName, _ := c.Get("username")

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid realname id")
		return
	}

	meta := services.RealnameOpMeta{
		IP:        c.ClientIP(),
		UserAgent: c.GetHeader("User-Agent"),
		RequestID: c.GetHeader("X-Request-ID"),
	}
	record, err := h.service.AdminApprove(uint(id), adminID.(uint), toString(adminName), meta)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, record)
}

// AdminReject 驳回实名认证
// @Summary 驳回实名认证
// @Tags AdminRealname
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "实名认证ID"
// @Param request body RejectRealnameRequest true "驳回原因"
// @Success 200 {object} response.Response{data=models.UserRealname}
// @Router /admin/realnames/{id}/reject [post]
func (h *RealnameHandler) AdminReject(c *gin.Context) {
	adminID, exists := c.Get("userID")
	if !exists {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "unauthorized")
		return
	}
	adminName, _ := c.Get("username")

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid realname id")
		return
	}

	var req RejectRealnameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	meta := services.RealnameOpMeta{
		IP:        c.ClientIP(),
		UserAgent: c.GetHeader("User-Agent"),
		RequestID: c.GetHeader("X-Request-ID"),
	}
	record, err := h.service.AdminReject(uint(id), adminID.(uint), toString(adminName), req.Reason, meta)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, record)
}

// AdminOps 获取实名认证操作记录
// @Summary 获取实名认证操作记录
// @Tags AdminRealname
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "实名认证ID"
// @Param current query int false "页码" default(1)
// @Param size query int false "每页数量" default(10)
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Router /admin/realnames/{id}/ops [get]
func (h *RealnameHandler) AdminOps(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid realname id")
		return
	}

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

	records, total, err := h.service.ListOps(uint(id), page, pageSize)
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

func uintPtr(v uint) *uint {
	return &v
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
