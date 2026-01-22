package handlers

import (
	"net/http"
	"strconv"
	"vhtunnel/console/models"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type TunnelHandler struct {
	tunnelService *services.TunnelService
	nodeService   *services.NodeService
}

func NewTunnelHandler() *TunnelHandler {
	return &TunnelHandler{
		tunnelService: services.NewTunnelService(),
		nodeService:   services.NewNodeService(),
	}
}

// List 获取隧道列表
// @Summary 获取隧道列表
// @Tags Tunnel
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param current query int false "页码" default(1)
// @Param size query int false "每页数量" default(10)
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Router /tunnels [get]
func (h *TunnelHandler) List(c *gin.Context) {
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

	userID := c.GetUint("userID")
	role := c.GetString("role")

	// 如果是管理员，可以查看所有；如果是普通用户，只能查看自己的
	// 这里简化处理：如果是Admin，传递0表示所有；如果是User，传递userID
	queryUserID := userID
	if models.UserType(role) == models.UserTypeAdmin {
		queryUserID = 0
	}

	tunnels, total, err := h.tunnelService.ListTunnels(queryUserID, page, pageSize)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{
		"records": tunnels,
		"total":   total,
		"current": page,
		"size":    pageSize,
	})
}

// Create 创建隧道
// @Summary 创建隧道
// @Tags Tunnel
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.Tunnel true "隧道信息"
// @Success 200 {object} response.Response{data=models.Tunnel}
// @Router /tunnels [post]
func (h *TunnelHandler) Create(c *gin.Context) {
	var tunnel models.Tunnel
	if err := c.ShouldBindJSON(&tunnel); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	userID := c.GetUint("userID")
	if err := h.tunnelService.CreateTunnelWithGuards(userID, &tunnel); err != nil {
		response.ErrorWithStatus(c, http.StatusForbidden, 403, err.Error())
		return
	}

	response.Success(c, tunnel)
}

// Update 更新隧道
// @Summary 更新隧道
// @Tags Tunnel
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "隧道ID"
// @Param request body map[string]interface{} true "更新信息"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /tunnels/{id} [put]
func (h *TunnelHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid tunnel id")
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	// 权限检查：确保只能修改自己的隧道（管理员除外）
	userID := c.GetUint("userID")
	role := c.GetString("role")
	isAdmin := models.UserType(role) == models.UserTypeAdmin

	tunnel, err := h.tunnelService.GetTunnel(uint(id))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusNotFound, 404, "tunnel not found")
		return
	}

	if !isAdmin && tunnel.UserID != userID {
		response.ErrorWithStatus(c, http.StatusForbidden, 403, "permission denied")
		return
	}

	// 过滤允许更新的字段
	var validFields []string
	if isAdmin {
		validFields = []string{"name", "node_id", "type", "local_ip", "local_port", "remote_port", "domain", "status"}
	} else {
		validFields = []string{"name", "local_ip", "local_port", "status"}
	}
	cleanUpdates := make(map[string]interface{})
	for _, field := range validFields {
		if v, ok := updates[field]; ok {
			cleanUpdates[field] = v
		}
	}

	if !isAdmin {
		if v, ok := cleanUpdates["status"]; ok {
			if statusStr, ok := v.(string); ok && statusStr != string(models.TunnelStatusDisabled) {
				response.ErrorWithStatus(c, http.StatusForbidden, 403, "permission denied")
				return
			}
		}
	}

	if len(cleanUpdates) == 0 {
		response.Success(c, gin.H{"message": "no valid fields to update"})
		return
	}

	if isAdmin {
		needOffline := false
		if v, ok := cleanUpdates["node_id"]; ok {
			if nodeIDFloat, ok := v.(float64); ok && uint(nodeIDFloat) != tunnel.NodeID {
				needOffline = true
			}
		}
		if _, ok := cleanUpdates["type"]; ok {
			needOffline = true
		}
		if _, ok := cleanUpdates["remote_port"]; ok {
			needOffline = true
		}
		if _, ok := cleanUpdates["domain"]; ok {
			needOffline = true
		}
		if needOffline {
			cleanUpdates["is_online"] = false
		}
	}

	if err := h.tunnelService.UpdateTunnel(uint(id), cleanUpdates); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "tunnel updated successfully"})
}

// Delete 删除隧道
// @Summary 删除隧道
// @Tags Tunnel
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "隧道ID"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /tunnels/{id} [delete]
func (h *TunnelHandler) Delete(c *gin.Context) {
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

	if err := h.tunnelService.DeleteTunnel(uint(id)); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "tunnel deleted successfully"})
}

// UpdateStatus 更新隧道在线状态 (供Server Node调用)
// @Summary 更新隧道在线状态
// @Tags Tunnel
// @Accept json
// @Produce json
// @Param id path int true "隧道ID"
// @Param request body map[string]string true "状态信息 {status: 'online'/'offline', token: 'node_token'}"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /tunnels/{id}/status [post]
func (h *TunnelHandler) UpdateStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid tunnel id")
		return
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	secret := c.GetHeader("X-Node-Secret")
	if secret == "" {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "X-Node-Secret header required")
		return
	}
	node, err := h.nodeService.GetNodeBySecret(secret)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "invalid node secret")
		return
	}

	tunnel, err := h.tunnelService.GetTunnel(uint(id))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusNotFound, 404, "tunnel not found")
		return
	}

	if tunnel.NodeID != node.ID {
		response.ErrorWithStatus(c, http.StatusForbidden, 403, "permission denied")
		return
	}

	isOnline := req.Status == "online"
	if isOnline && tunnel.Status != models.TunnelStatusActive {
		response.ErrorWithStatus(c, http.StatusForbidden, 403, "tunnel is disabled")
		return
	}
	if err := h.tunnelService.UpdateTunnelStatus(uint(id), isOnline); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "status updated"})
}

// GetUserTunnels 获取当前用户的隧道配置 (供Client同步使用)
// @Summary 获取当前用户的隧道配置
// @Tags Tunnel
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]models.Tunnel}
// @Router /tunnels/my [get]
func (h *TunnelHandler) GetMyTunnels(c *gin.Context) {
	userID := c.GetUint("userID")

	tunnels, err := h.tunnelService.GetUserTunnels(userID)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, tunnels)
}

// CheckPermission 检查隧道权限 (供Server Node调用)
// @Summary 检查隧道权限
// @Tags Tunnel
// @Accept json
// @Produce json
// @Param request body map[string]interface{} true "检查信息 {tunnel_id, username}"
// @Success 200 {object} response.Response{data=map[string]bool}
// @Router /tunnels/check_permission [post]
func (h *TunnelHandler) CheckPermission(c *gin.Context) {
	var req struct {
		TunnelID uint   `json:"tunnel_id"`
		UserID   uint   `json:"user_id"`
		Username string `json:"username"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	secret := c.GetHeader("X-Node-Secret")
	if secret == "" {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "X-Node-Secret header required")
		return
	}
	node, err := h.nodeService.GetNodeBySecret(secret)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "invalid node secret")
		return
	}

	tunnel, err := h.tunnelService.GetTunnel(req.TunnelID)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusNotFound, 404, "tunnel not found")
		return
	}

	if tunnel.NodeID != node.ID {
		response.ErrorWithStatus(c, http.StatusForbidden, 403, "permission denied")
		return
	}

	if req.UserID > 0 {
		if tunnel.UserID != req.UserID {
			response.ErrorWithStatus(c, http.StatusForbidden, 403, "permission denied")
			return
		}
	} else {
		if tunnel.User.Username != req.Username {
			response.ErrorWithStatus(c, http.StatusForbidden, 403, "permission denied")
			return
		}
	}

	if tunnel.Status != models.TunnelStatusActive {
		response.ErrorWithStatus(c, http.StatusForbidden, 403, "tunnel is disabled")
		return
	}

	response.Success(c, gin.H{"allowed": true})
}
