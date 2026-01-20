package handlers

import (
	"net/http"
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type NodeHandler struct{}

func NewNodeHandler() *NodeHandler {
	return &NodeHandler{}
}

// NodeRegisterRequest 节点注册请求
type NodeRegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	IP       string `json:"ip" binding:"required"`
	BindPort int    `json:"bind_port" binding:"required"`
	Version  string `json:"version"`
}

// Register 注册节点 (Server -> Console)
// 这是一个内部接口，实际上应该有 Server 端的 Token 认证，这里简化处理
func (h *NodeHandler) Register(c *gin.Context) {
	var req NodeRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := database.DB
	var node models.ServerNode

	// 检查节点是否存在
	err := db.Where("name = ?", req.Name).First(&node).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// 创建新节点
			node = models.ServerNode{
				Name:     req.Name,
				IP:       req.IP,
				BindPort: req.BindPort,
				Status:   models.NodeStatusOnline,
				// Version 和 LastHeartbeat 暂时没有在模型中定义，先忽略
			}
			if err := db.Create(&node).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create node"})
				return
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
	} else {
		// 更新节点信息
		updates := map[string]interface{}{
			"ip":         req.IP,
			"bind_port":  req.BindPort,
			"status":     models.NodeStatusOnline,
			"updated_at": time.Now(),
		}
		if err := db.Model(&node).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update node"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Node registered successfully",
		"node_id": node.ID,
	})
}
