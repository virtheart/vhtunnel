package handlers

import (
	"net/http"
	"strconv"
	"time"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type OperationLogHandler struct {
	service *services.OperationLogService
}

func NewOperationLogHandler() *OperationLogHandler {
	return &OperationLogHandler{
		service: services.NewOperationLogService(),
	}
}

// AdminLogs 获取管理员操作日志
// @Summary 获取管理员操作日志
// @Tags OperationLog
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param current query int false "页码" default(1)
// @Param size query int false "每页数量" default(10)
// @Param admin_id query int false "管理员ID"
// @Param status_code query int false "状态码"
// @Param route query string false "路由"
// @Param from query string false "开始时间 (RFC3339)"
// @Param to query string false "结束时间 (RFC3339)"
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Router /admin/logs/admin [get]
func (h *OperationLogHandler) AdminLogs(c *gin.Context) {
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

	adminID, _ := strconv.Atoi(c.Query("admin_id"))
	statusCode, _ := strconv.Atoi(c.Query("status_code"))
	route := c.Query("route")

	from, err := parseRFC3339Ptr(c.Query("from"))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid from time")
		return
	}
	to, err := parseRFC3339Ptr(c.Query("to"))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid to time")
		return
	}

	records, total, err := h.service.ListAdminLogs(page, pageSize, services.AdminLogQuery{
		AdminID:    uint(adminID),
		Route:      route,
		StatusCode: statusCode,
		From:       from,
		To:         to,
	})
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

// UserLogs 获取用户操作日志
// @Summary 获取用户操作日志
// @Tags OperationLog
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param current query int false "页码" default(1)
// @Param size query int false "每页数量" default(10)
// @Param user_id query int false "用户ID"
// @Param status_code query int false "状态码"
// @Param route query string false "路由"
// @Param from query string false "开始时间 (RFC3339)"
// @Param to query string false "结束时间 (RFC3339)"
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Router /admin/logs/user [get]
func (h *OperationLogHandler) UserLogs(c *gin.Context) {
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

	userID, _ := strconv.Atoi(c.Query("user_id"))
	statusCode, _ := strconv.Atoi(c.Query("status_code"))
	route := c.Query("route")

	from, err := parseRFC3339Ptr(c.Query("from"))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid from time")
		return
	}
	to, err := parseRFC3339Ptr(c.Query("to"))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid to time")
		return
	}

	records, total, err := h.service.ListUserLogs(page, pageSize, services.UserLogQuery{
		UserID:     uint(userID),
		Route:      route,
		StatusCode: statusCode,
		From:       from,
		To:         to,
	})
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

// AllLogs 获取所有操作日志（混合）
// @Summary 获取所有操作日志（混合）
// @Tags OperationLog
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param current query int false "页码" default(1)
// @Param size query int false "每页数量" default(10)
// @Param type query string false "日志类型(user/admin/all)" default(all)
// @Param user_id query int false "用户ID"
// @Param admin_id query int false "管理员ID"
// @Param status_code query int false "状态码"
// @Param route query string false "路由"
// @Param from query string false "开始时间 (RFC3339)"
// @Param to query string false "结束时间 (RFC3339)"
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Router /admin/logs/all [get]
func (h *OperationLogHandler) AllLogs(c *gin.Context) {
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

	logType := c.Query("type")
	userID, _ := strconv.Atoi(c.Query("user_id"))
	adminID, _ := strconv.Atoi(c.Query("admin_id"))
	statusCode, _ := strconv.Atoi(c.Query("status_code"))
	route := c.Query("route")

	from, err := parseRFC3339Ptr(c.Query("from"))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid from time")
		return
	}
	to, err := parseRFC3339Ptr(c.Query("to"))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid to time")
		return
	}

	records, total, err := h.service.ListAllLogs(page, pageSize, services.AllLogQuery{
		Type:       logType,
		UserID:     uint(userID),
		AdminID:    uint(adminID),
		Route:      route,
		StatusCode: statusCode,
		From:       from,
		To:         to,
	})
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

func parseRFC3339Ptr(v string) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
