package services

import (
	"fmt"
	"math/rand"
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"gorm.io/gorm"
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

func (s *NodeService) GetAvailableNodes(freeOnly bool) ([]models.ServerNode, error) {
	offlineThreshold := time.Now().Add(-1 * time.Minute)
	database.DB.Model(&models.ServerNode{}).
		Where("status = ? AND heartbeat_at < ?", models.NodeStatusOnline, offlineThreshold).
		Update("status", models.NodeStatusOffline)

	db := database.DB.Where("status = ?", models.NodeStatusOnline)
	if freeOnly {
		db = db.Where("is_free_node = ?", true)
	}
	var nodes []models.ServerNode
	if err := db.Find(&nodes).Error; err != nil {
		return nil, err
	}
	return nodes, nil
}

type NodeStats struct {
	Total   int64 `json:"total"`
	Online  int64 `json:"online"`
	Offline int64 `json:"offline"`
}

// GetNodeStats 获取节点统计信息
func (s *NodeService) GetNodeStats() (*NodeStats, error) {
	var stats NodeStats
	db := database.DB.Model(&models.ServerNode{})

	if err := db.Count(&stats.Total).Error; err != nil {
		return nil, err
	}
	if err := db.Where("status = ?", models.NodeStatusOnline).Count(&stats.Online).Error; err != nil {
		return nil, err
	}
	stats.Offline = stats.Total - stats.Online

	return &stats, nil
}

// GetNode 获取单个节点信息
func (s *NodeService) GetNode(id uint) (*models.ServerNode, error) {
	var node models.ServerNode
	if err := database.DB.First(&node, id).Error; err != nil {
		return nil, err
	}
	return &node, nil
}

type NodeRankItem struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Region      string `json:"region"`
	Provider    string `json:"provider"`
	TunnelCount int64  `json:"tunnel_count"`
	Status      string `json:"status"`
	Load        int    `json:"load"`
}

// GetNodeLoadRanking 获取节点负载排名 (按隧道数)
func (s *NodeService) GetNodeLoadRanking() ([]NodeRankItem, error) {
	var items []NodeRankItem
	// 关联 Tunnel 表统计活跃隧道数
	// 这里简化处理，直接查询 ServerNode 并 count 关联的 Active Tunnels
	// 注意：更严谨的做法是 Group By node_id join Tunnels

	err := database.DB.Table("vh_server_nodes n").
		Select("n.id, n.name, n.region, n.provider, n.status, COUNT(t.id) as tunnel_count").
		Joins("LEFT JOIN vh_tunnels t ON t.node_id = n.id AND t.status = ? AND t.deleted_at IS NULL", models.TunnelStatusActive).
		Where("n.deleted_at IS NULL").
		Group("n.id").
		Order("tunnel_count desc").
		Scan(&items).Error

	if err != nil {
		return nil, err
	}

	// 从 Redis 获取真实负载数据
	metricsService := NewNodeMetricsService()

	for i := range items {
		// 默认负载为 0
		items[i].Load = 0

		if items[i].Status == string(models.NodeStatusOnline) {
			// 获取实时指标
			metrics, found, _ := metricsService.Get(items[i].ID)
			if found && metrics != nil {
				// 计算综合负载: (CPU + Mem) / 2
				// 如果有其他权重考量，可以调整算法，例如 CPU * 0.7 + Mem * 0.3
				load := (metrics.CPUPct + metrics.MemPct) / 2
				items[i].Load = int(load)
			}
		}

		// 确保负载不超过 100
		if items[i].Load > 100 {
			items[i].Load = 100
		}
	}

	return items, nil
}

// GetGlobalConcurrencyTrend 获取全网并发趋势 (近24小时)
// 注意：目前没有历史并发数据表，这里生成模拟数据用于演示
func (s *NodeService) GetGlobalConcurrencyTrend() ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	now := time.Now()
	startTime := now.Add(-24 * time.Hour)

	// 生成24个点的数据
	for i := 0; i <= 24; i++ {
		t := startTime.Add(time.Duration(i) * time.Hour)

		// 模拟并发数：基础值 500 + 随机波动 0-200 + 时间正弦波动
		// 让曲线看起来自然一点
		hour := t.Hour()
		base := 500

		// 晚高峰 (19-23点) 增加并发
		if hour >= 19 && hour <= 23 {
			base += 300
		}
		// 凌晨 (1-5点) 减少并发
		if hour >= 1 && hour <= 5 {
			base -= 200
		}

		// 随机波动
		noise := rand.Intn(100)

		total := base + noise
		if total < 0 {
			total = 0
		}

		result = append(result, map[string]interface{}{
			"time":  t.Format("15:04"),
			"value": total,
		})
	}

	return result, nil
}

func (s *NodeService) GetNodeBySecret(secret string) (*models.ServerNode, error) {
	var node models.ServerNode
	if err := database.DB.Where("secret = ?", secret).First(&node).Error; err != nil {
		return nil, err
	}
	return &node, nil
}

// CheckNodeExists 检查节点是否存在 (名称或IP)
func (s *NodeService) CheckNodeExists(name, ip string) error {
	var count int64
	// 检查名称
	if err := database.DB.Unscoped().Model(&models.ServerNode{}).Where("name = ?", name).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("node name '%s' already exists", name)
	}

	// 检查IP
	if ip != "" {
		if err := database.DB.Unscoped().Model(&models.ServerNode{}).Where("ip = ?", ip).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("node ip '%s' already exists", ip)
		}
	}
	return nil
}

// CreateNode 创建节点
func (s *NodeService) CreateNode(node *models.ServerNode) error {
	// 检查节点是否存在
	if err := s.CheckNodeExists(node.Name, node.IP); err != nil {
		return err
	}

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
	return database.DB.Unscoped().Delete(&models.ServerNode{}, id).Error
}

// HeartbeatWithSecret 节点心跳 (使用 Secret)
func (s *NodeService) HeartbeatWithSecret(secret string) error {
	// 根据 Secret 查找节点并更新心跳时间和状态
	result := database.DB.Model(&models.ServerNode{}).
		Where("secret = ?", secret).
		Updates(map[string]interface{}{
			"heartbeat_at": time.Now(),
			"status":       models.NodeStatusOnline,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return database.ErrNotFound // Secret无效
	}
	return nil
}

// ConnectNodeWithSecret 节点连接 (验证 Secret)
func (s *NodeService) ConnectNodeWithSecret(name, secret, ip string, port int) error {
	var existing models.ServerNode
	// 根据 Secret 查找节点
	// 注意：Secret 必须是唯一的
	if err := database.DB.Where("secret = ?", secret).First(&existing).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("invalid secret: node not found")
		}
		return err
	}

	// 更新节点信息
	updates := map[string]interface{}{
		"status":       models.NodeStatusOnline,
		"heartbeat_at": time.Now(),
		// 允许节点更新自己的 IP 和端口
		// "ip":        ip,
		// 注意：如果 IP 是 127.0.0.1 或 0.0.0.0 等无效外网 IP，不应该覆盖数据库中可能已存在的有效 IP
		"bind_port": port,
	}

	// 只有当传入的 IP 有效且不为 0.0.0.0/127.0.0.1 时才更新
	if ip != "" && ip != "0.0.0.0" && ip != "127.0.0.1" && ip != "::1" {
		updates["ip"] = ip
	}

	// 如果传入了名称且不为空，也可以更新名称
	if name != "" {
		updates["name"] = name
	}

	// 节点上线时，重置该节点下所有隧道的在线状态为离线
	// 防止因异常退出导致的状态不一致
	if err := database.DB.Model(&models.Tunnel{}).
		Where("node_id = ? AND is_online = ?", existing.ID, true).
		Update("is_online", false).Error; err != nil {
		return fmt.Errorf("reset tunnels status failed: %v", err)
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
