package handlers

import (
	"net/http"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	trafficService *services.TrafficService
	tunnelService  *services.TunnelService
	nodeService    *services.NodeService
	userService    *services.UserService
}

func NewDashboardHandler() *DashboardHandler {
	return &DashboardHandler{
		trafficService: services.NewTrafficService(),
		tunnelService:  services.NewTunnelService(),
		nodeService:    services.NewNodeService(),
		userService:    services.NewUserService(),
	}
}

// GetAdminStats 获取管理员仪表盘统计数据
func (h *DashboardHandler) GetAdminStats(c *gin.Context) {
	// 1. 获取流量统计
	totalIn, totalOut, err := h.trafficService.GetGlobalTotalTraffic()
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, "failed to get traffic stats: "+err.Error())
		return
	}

	trafficTrend, err := h.trafficService.GetGlobalTrafficTrend()
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, "failed to get traffic trend: "+err.Error())
		return
	}

	todayTraffic, yesterdayTraffic, trafficGrowth, err := h.trafficService.GetTrafficStatsComparison()
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, "failed to get traffic comparison: "+err.Error())
		return
	}

	topTunnels, err := h.trafficService.GetTopTunnels(5)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, "failed to get top tunnels: "+err.Error())
		return
	}

	topUsers, err := h.trafficService.GetTopUsers(5)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, "failed to get top users: "+err.Error())
		return
	}

	protocolStats, err := h.trafficService.GetProtocolTrafficStats()
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, "failed to get protocol stats: "+err.Error())
		return
	}

	// 2. 获取隧道统计
	tunnelStats, err := h.tunnelService.GetTunnelStats()
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, "failed to get tunnel stats: "+err.Error())
		return
	}

	// 3. 获取节点统计
	nodeStats, err := h.nodeService.GetNodeStats()
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, "failed to get node stats: "+err.Error())
		return
	}

	nodeRanking, err := h.nodeService.GetNodeLoadRanking()
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, "failed to get node ranking: "+err.Error())
		return
	}

	// 4. 获取用户统计
	userCount, err := h.userService.GetUserCount()
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, "failed to get user stats: "+err.Error())
		return
	}

	newUsersToday, err := h.userService.GetUserGrowth()
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, "failed to get user growth: "+err.Error())
		return
	}

	response.Success(c, gin.H{
		"traffic": gin.H{
			"total_in":  totalIn,
			"total_out": totalOut,
			"trend":     trafficTrend,
			"comparison": gin.H{
				"today":     todayTraffic,
				"yesterday": yesterdayTraffic,
				"growth":    trafficGrowth,
			},
			"top_tunnels": topTunnels,
			"top_users":   topUsers,
			"protocol":    protocolStats,
		},
		"tunnels": tunnelStats,
		"nodes": gin.H{
			"stats":   nodeStats,
			"ranking": nodeRanking,
		},
		"users": gin.H{
			"total":     userCount,
			"new_today": newUsersToday,
		},
	})
}
