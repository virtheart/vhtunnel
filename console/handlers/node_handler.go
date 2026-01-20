package handlers

import (
	"net/http"
	"strconv"
	"vhtunnel/console/config"
	"vhtunnel/console/models"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type NodeHandler struct {
	nodeService *services.NodeService
}

func NewNodeHandler() *NodeHandler {
	return &NodeHandler{
		nodeService: services.NewNodeService(),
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

	if err := h.nodeService.CreateNode(&node); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, node)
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
	nodes, err := h.nodeService.GetAllNodes()
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, nodes)
}

// Connect 节点连接 (自动注册/上线)
// @Summary 节点连接
// @Tags Node
// @Accept json
// @Produce json
// @Param request body models.ServerNode true "节点信息(含Token)"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /nodes/connect [post]
func (h *NodeHandler) Connect(c *gin.Context) {
	var node models.ServerNode
	if err := c.ShouldBindJSON(&node); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	if node.Token == "" {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "token is required")
		return
	}

	// 这里可以添加全局 Secret 验证逻辑，如果需要的话

	// 验证 Secret
	// 优先从 Query 获取，也可以从 Header 获取 (X-Node-Secret)
	secret := c.Query("secret")
	if secret == "" {
		secret = c.GetHeader("X-Node-Secret")
	}

	if secret != config.GlobalConfig.Server.NodeSecret {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "invalid node secret")
		return
	}

	if err := h.nodeService.ConnectNode(&node); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "connected successfully"})
}

// Heartbeat 节点心跳
// @Summary 节点心跳
// @Tags Node
// @Accept json
// @Produce json
// @Param token query string true "节点Token"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /nodes/heartbeat [post]
func (h *NodeHandler) Heartbeat(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "token is required")
		return
	}

	if err := h.nodeService.Heartbeat(token); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "heartbeat received"})
}
