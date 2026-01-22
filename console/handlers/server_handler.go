package handlers

import (
	"net/http"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type ServerHandler struct {
	concurrencyService *services.ConcurrencyService
	nodeService        *services.NodeService
}

func NewServerHandler() *ServerHandler {
	return &ServerHandler{
		concurrencyService: services.NewConcurrencyService(),
		nodeService:        services.NewNodeService(),
	}
}

// ReportConcurrency 处理服务端并发上报
func (h *ServerHandler) ReportConcurrency(c *gin.Context) {
	// 验证节点身份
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

	var counts map[uint]int64
	if err := c.ShouldBindJSON(&counts); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	if err := h.concurrencyService.UpdateNodeConcurrency(node.ID, counts); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, nil)
}
