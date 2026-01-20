package services

import (
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"
)

type NodeService struct{}

func NewNodeService() *NodeService {
	return &NodeService{}
}

// ListNodes 获取节点列表 (分页)
func (s *NodeService) ListNodes(page, pageSize int) ([]models.ServerNode, int64, error) {
	var nodes []models.ServerNode
	var total int64

	// 自动更新节点状态：超过1分钟未更新心跳则标记为离线
	// 注意：这里仅更新内存中的状态或数据库中的状态，取决于需求
	// 简单起见，我们可以在查询前先执行一次批量更新
	// 但批量更新可能影响性能，这里仅在查询时动态判断或由定时任务处理
	// 为了确保数据准确性，这里执行一次更新
	offlineThreshold := time.Now().Add(-1 * time.Minute)
	database.DB.Model(&models.ServerNode{}).
		Where("status = ? AND heartbeat_at < ?", models.NodeStatusOnline, offlineThreshold).
		Update("status", models.NodeStatusOffline)

	db := database.DB.Model(&models.ServerNode{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Find(&nodes).Error; err != nil {
		return nil, 0, err
	}

	return nodes, total, nil
}

// GetAllNodes 获取所有可用节点 (不分页)
func (s *NodeService) GetAllNodes() ([]models.ServerNode, error) {
	// 同样先更新过期节点状态
	offlineThreshold := time.Now().Add(-1 * time.Minute)
	database.DB.Model(&models.ServerNode{}).
		Where("status = ? AND heartbeat_at < ?", models.NodeStatusOnline, offlineThreshold).
		Update("status", models.NodeStatusOffline)

	var nodes []models.ServerNode
	if err := database.DB.Where("status = ?", models.NodeStatusOnline).Find(&nodes).Error; err != nil {
		return nil, err
	}
	return nodes, nil
}

// GetNode 获取节点详情
func (s *NodeService) GetNode(id uint) (*models.ServerNode, error) {
	var node models.ServerNode
	if err := database.DB.First(&node, id).Error; err != nil {
		return nil, err
	}
	return &node, nil
}

// CreateNode 创建节点
func (s *NodeService) CreateNode(node *models.ServerNode) error {
	// 创建时初始化心跳时间，避免立即过期
	node.HeartbeatAt = time.Now()
	return database.DB.Create(node).Error
}

// UpdateNode 更新节点
func (s *NodeService) UpdateNode(id uint, updates map[string]interface{}) error {
	return database.DB.Model(&models.ServerNode{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteNode 删除节点
func (s *NodeService) DeleteNode(id uint) error {
	return database.DB.Delete(&models.ServerNode{}, id).Error
}

// Heartbeat 节点心跳
func (s *NodeService) Heartbeat(token string) error {
	// 根据Token查找节点并更新心跳时间和状态
	result := database.DB.Model(&models.ServerNode{}).
		Where("token = ?", token).
		Updates(map[string]interface{}{
			"heartbeat_at": time.Now(),
			"status":       models.NodeStatusOnline,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return database.ErrNotFound // Token无效
	}
	return nil
}

// ConnectNode 节点连接 (自动注册/上线)
func (s *NodeService) ConnectNode(node *models.ServerNode) error {
	var existing models.ServerNode
	err := database.DB.Where("token = ?", node.Token).First(&existing).Error
	if err != nil {
		if err == database.ErrNotFound {
			// 不存在则创建
			// 如果没有Token，生成一个 (虽然这里传入的应该已经有了)
			// node.Token = ... 
			node.Status = models.NodeStatusOnline
			node.HeartbeatAt = time.Now()
			return database.DB.Create(node).Error
		}
		// 数据库错误，忽略，可能表不存在
		// 但为了健壮性，我们尝试创建
		return database.DB.Create(node).Error
	}

	// 存在则更新
	updates := map[string]interface{}{
		"name":         node.Name,
		"ip":           node.IP,
		"bind_port":    node.BindPort,
		"status":       models.NodeStatusOnline,
		"heartbeat_at": time.Now(),
	}
	return database.DB.Model(&existing).Updates(updates).Error
}

// GetNodeByToken 根据Token获取节点
func (s *NodeService) GetNodeByToken(token string) (*models.ServerNode, error) {
	var node models.ServerNode
	if err := database.DB.Where("token = ?", token).First(&node).Error; err != nil {
		return nil, err
	}
	return &node, nil
}
