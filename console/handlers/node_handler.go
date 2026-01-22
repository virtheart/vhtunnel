package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
	"vhtunnel/console/models"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type NodeHandler struct {
	nodeService       *services.NodeService
	membershipService *services.MembershipService
}

func NewNodeHandler() *NodeHandler {
	return &NodeHandler{
		nodeService:       services.NewNodeService(),
		membershipService: services.NewMembershipService(),
	}
}

// List 获取节点列表
// @Summary 获取节点列表
// @Tags Node
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param current query int false "页码" default(1)
// @Param size query int false "每页数量" default(10)
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Router /nodes [get]
func (h *NodeHandler) List(c *gin.Context) {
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

	nodes, total, err := h.nodeService.ListNodes(page, pageSize)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{
		"records": nodes,
		"total":   total,
		"current": page,
		"size":    pageSize,
	})
}

// Create 创建节点
// @Summary 创建节点
// @Tags Node
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.ServerNode true "节点信息"
// @Success 200 {object} response.Response{data=models.ServerNode}
// @Router /nodes [post]
func (h *NodeHandler) Create(c *gin.Context) {
	var node models.ServerNode
	if err := c.ShouldBindJSON(&node); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	// 检查节点是否存在
	if err := h.nodeService.CheckNodeExists(node.Name, node.IP); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	if err := h.nodeService.CreateNode(&node); err != nil {
		if strings.Contains(err.Error(), "already exists") {
			response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, node)
}

// GetSecret 获取节点密钥
// @Summary 获取节点密钥
// @Tags Node
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "节点ID"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /nodes/{id}/secret [get]
func (h *NodeHandler) GetSecret(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid node id")
		return
	}

	node, err := h.nodeService.GetNode(uint(id))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{
		"secret": node.Secret,
	})
}

// AddNode 添加节点 (管理员手动添加，生成 Secret)
// @Summary 添加节点
// @Tags Node
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.ServerNode true "节点信息"
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Router /nodes/add [post]
func (h *NodeHandler) AddNode(c *gin.Context) {
	var node models.ServerNode
	if err := c.ShouldBindJSON(&node); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	// 验证 IP 格式
	if node.IP != "" && net.ParseIP(node.IP) == nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid IP address")
		return
	}

	// 检查节点是否存在
	if err := h.nodeService.CheckNodeExists(node.Name, node.IP); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	secretBytes := make([]byte, 16)
	if _, err := rand.Read(secretBytes); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, "generate secret failed")
		return
	}
	node.Secret = "ns_" + hex.EncodeToString(secretBytes)

	// 强制设置状态为离线，等待节点连接
	node.Status = models.NodeStatusOffline

	if err := h.nodeService.CreateNode(&node); err != nil {
		if strings.Contains(err.Error(), "already exists") {
			response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{
		"id":        node.ID,
		"name":      node.Name,
		"secret":    node.Secret,
		"bind_port": node.BindPort,
	})
}

// Update 更新节点
// @Summary 更新节点
// @Tags Node
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "节点ID"
// @Param request body map[string]interface{} true "更新信息"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /nodes/{id} [put]
func (h *NodeHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid node id")
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	if err := h.nodeService.UpdateNode(uint(id), updates); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "node updated successfully"})
}

// Delete 删除节点
// @Summary 删除节点
// @Tags Node
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "节点ID"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /nodes/{id} [delete]
func (h *NodeHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid node id")
		return
	}

	if err := h.nodeService.DeleteNode(uint(id)); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "node deleted successfully"})
}

// GetAvailable 获取可用节点列表 (公开接口，或需登录)
// @Summary 获取可用节点列表
// @Tags Node
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]models.ServerNode}
// @Router /nodes/available [get]
func (h *NodeHandler) GetAvailable(c *gin.Context) {
	userID := c.GetUint("userID")
	plan, _, err := h.membershipService.GetEffectivePlanByUserID(userID)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	nodes, err := h.nodeService.GetAvailableNodes(plan.Name == "Free")
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, nodes)
}

// Connect 节点连接 (验证 Secret 上线)
// @Summary 节点连接
// @Tags Node
// @Accept json
// @Produce json
// @Param request body models.ServerNode true "节点信息(含Name/Secret)"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /nodes/connect [post]
func (h *NodeHandler) Connect(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
		IP   string `json:"ip"`
		Port int    `json:"bind_port"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	// 验证 Secret (必须从 Header X-Node-Secret 获取)
	secret := c.GetHeader("X-Node-Secret")
	if secret == "" {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "X-Node-Secret header required")
		return
	}

	// 不再支持自动注册，必须验证数据库中是否存在该节点且 Secret 匹配
	err := h.nodeService.ConnectNodeWithSecret(req.Name, secret, req.IP, req.Port)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "authentication failed: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "connected successfully"})
}

// Heartbeat 节点心跳
// @Summary 节点心跳
// @Tags Node
// @Accept json
// @Produce json
// @Param token query string false "节点Token(废弃)"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /nodes/heartbeat [post]
func (h *NodeHandler) Heartbeat(c *gin.Context) {
	secret := c.GetHeader("X-Node-Secret")
	if secret == "" {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "X-Node-Secret header required")
		return
	}

	var metricsReq struct {
		CPUPct    float64 `json:"cpu_pct"`
		MemPct    float64 `json:"mem_pct"`
		ConnCount int     `json:"conn_count"`
	}
	_ = c.ShouldBindJSON(&metricsReq)

	node, err := h.nodeService.GetNodeBySecret(secret)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "invalid node secret")
		return
	}

	if err := h.nodeService.HeartbeatWithSecret(secret); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	metricsService := services.NewNodeMetricsService()
	metrics := &services.NodeMetrics{
		CPUPct:    metricsReq.CPUPct,
		MemPct:    metricsReq.MemPct,
		ConnCount: metricsReq.ConnCount,
	}
	if err := metricsService.Set(node.ID, metrics, 15*time.Second); err != nil {
		log.Printf("node metrics set failed: node_id=%d err=%v", node.ID, err)
	}
	if err := metricsService.RecordHistory(node.ID, metrics); err != nil {
		log.Printf("node metrics history record failed: node_id=%d err=%v", node.ID, err)
	}

	response.Success(c, gin.H{"message": "heartbeat received"})
}

// GetMetricsHistory 获取节点指标历史
func (h *NodeHandler) GetMetricsHistory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid node id")
		return
	}

	metricsService := services.NewNodeMetricsService()
	// 获取最近1小时数据
	history, err := metricsService.GetHistory(uint(id), 1*time.Hour)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, history)
}
