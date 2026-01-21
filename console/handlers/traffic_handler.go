package handlers

import (
	"net/http"
	"strconv"
	"vhtunnel/console/models"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type TrafficHandler struct {
	trafficService *services.TrafficService
	nodeService    *services.NodeService
	tunnelService  *services.TunnelService
}

func NewTrafficHandler() *TrafficHandler {
	handler := &TrafficHandler{
		trafficService: services.NewTrafficService(),
		nodeService:    services.NewNodeService(),
		tunnelService:  services.NewTunnelService(),
	}

	// 启动定时同步任务
	handler.trafficService.StartSyncTask()

	return handler
}

// ReportTraffic 处理服务端流量上报
func (h *TrafficHandler) ReportTraffic(c *gin.Context) {
	// 验证节点身份
	secret := c.GetHeader("X-Node-Secret")
	if secret == "" {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "X-Node-Secret header required")
		return
	}
	if _, err := h.nodeService.GetNodeBySecret(secret); err != nil {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "invalid node secret")
		return
	}

	var data []services.TrafficData
	if err := c.ShouldBindJSON(&data); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	if err := h.trafficService.ReportTraffic(data); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, nil)
}

// GetDashboardStats 获取用户仪表盘流量统计 (近24小时)
func (h *TrafficHandler) GetDashboardStats(c *gin.Context) {
	userID := c.GetUint("userID")

	in, out, err := h.trafficService.GetUserTotalTraffic(userID)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	trend, err := h.trafficService.GetUserTrafficTrend(userID)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{
		"total_in":  in,
		"total_out": out,
		"trend":     trend,
	})
}

// GetTunnelHistory 获取隧道历史流量 (近24小时)
func (h *TrafficHandler) GetTunnelHistory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid tunnel id")
		return
	}

	// 权限检查
	userID := c.GetUint("userID")
	role := c.GetString("role")

	tunnel, err := h.tunnelService.GetTunnel(uint(id))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusNotFound, 404, "tunnel not found")
		return
	}

	if models.UserType(role) != models.UserTypeAdmin && tunnel.UserID != userID {
		response.ErrorWithStatus(c, http.StatusForbidden, 403, "permission denied")
		return
	}

	logs, err := h.trafficService.GetHistoryTraffic(uint(id))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, logs)
}

// GetTunnelLive 获取隧道实时流量
func (h *TrafficHandler) GetTunnelLive(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid tunnel id")
		return
	}

	// 权限检查
	userID := c.GetUint("userID")
	role := c.GetString("role")

	tunnel, err := h.tunnelService.GetTunnel(uint(id))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusNotFound, 404, "tunnel not found")
		return
	}

	if models.UserType(role) != models.UserTypeAdmin && tunnel.UserID != userID {
		response.ErrorWithStatus(c, http.StatusForbidden, 403, "permission denied")
		return
	}

	data, err := h.trafficService.GetLiveTraffic(uint(id))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, data)
}

// GetNodeHistory 获取节点历史流量 (近24小时)
func (h *TrafficHandler) GetNodeHistory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid node id")
		return
	}

	// 节点流量信息目前允许登录用户查看
	// 如果需要严格权限控制，可以只允许 Admin

	trend, err := h.trafficService.GetNodeTrafficTrend(uint(id))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, trend)
}
