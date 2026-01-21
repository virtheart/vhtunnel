package services

import (
	"fmt"
	"vhtunnel/console/database"
	"vhtunnel/console/models"
)

type TunnelService struct{}

func NewTunnelService() *TunnelService {
	return &TunnelService{}
}

// ListTunnels 获取隧道列表 (分页, 可选UserID过滤)
func (s *TunnelService) ListTunnels(userID uint, page, pageSize int) ([]models.Tunnel, int64, error) {
	var tunnels []models.Tunnel
	var total int64

	db := database.DB.Model(&models.Tunnel{})
	if userID > 0 {
		db = db.Where("user_id = ?", userID)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	// 预加载关联的 Node 和 User 信息
	if err := db.Preload("Node").Preload("User").Offset(offset).Limit(pageSize).Find(&tunnels).Error; err != nil {
		return nil, 0, err
	}

	// 逻辑修正：如果隧道已禁用，强制标记为离线
	for i := range tunnels {
		if tunnels[i].Status == models.TunnelStatusDisabled {
			tunnels[i].IsOnline = false
		}
	}

	return tunnels, total, nil
}

// GetUserTunnels 获取用户的所有隧道 (无分页, 用于Client同步)
func (s *TunnelService) GetUserTunnels(userID uint) ([]models.Tunnel, error) {
	var tunnels []models.Tunnel
	if err := database.DB.Where("user_id = ?", userID).Preload("Node").Find(&tunnels).Error; err != nil {
		return nil, err
	}

	// 逻辑修正：如果隧道已禁用，强制标记为离线
	for i := range tunnels {
		if tunnels[i].Status == models.TunnelStatusDisabled {
			tunnels[i].IsOnline = false
		}
	}

	return tunnels, nil
}

// GetTunnel 获取隧道详情
func (s *TunnelService) GetTunnel(id uint) (*models.Tunnel, error) {
	var tunnel models.Tunnel
	if err := database.DB.Preload("Node").Preload("User").First(&tunnel, id).Error; err != nil {
		return nil, err
	}
	return &tunnel, nil
}

// CreateTunnel 创建隧道
func (s *TunnelService) CreateTunnel(tunnel *models.Tunnel) error {
	return database.DB.Create(tunnel).Error
}

func (s *TunnelService) CreateTunnelWithGuards(userID uint, tunnel *models.Tunnel) error {
	membershipService := NewMembershipService()
	nodeMetricsService := NewNodeMetricsService()
	concurrencyService := NewConcurrencyService()
	nodeService := NewNodeService()

	plan, _, err := membershipService.GetEffectivePlanByUserID(userID)
	if err != nil {
		return err
	}

	var userTunnelCount int64
	if err := database.DB.Model(&models.Tunnel{}).Where("user_id = ? AND deleted_at IS NULL", userID).Count(&userTunnelCount).Error; err != nil {
		return err
	}
	if int(userTunnelCount) >= plan.MaxTunnels {
		return fmt.Errorf("tunnel quota exceeded")
	}

	currentConcurrency, err := concurrencyService.GetUserConcurrency(userID)
	if err != nil {
		return err
	}
	if currentConcurrency >= plan.MaxTotalConcurrency {
		return fmt.Errorf("concurrency quota exceeded")
	}

	node, err := nodeService.GetNode(tunnel.NodeID)
	if err != nil {
		return err
	}
	if node.Status != models.NodeStatusOnline {
		return fmt.Errorf("node is offline")
	}
	if plan.Name == "Free" && !node.IsFreeNode {
		return fmt.Errorf("free plan requires free node")
	}

	var nodeTunnelCount int64
	if err := database.DB.Model(&models.Tunnel{}).Where("node_id = ? AND status = ? AND deleted_at IS NULL", tunnel.NodeID, models.TunnelStatusActive).Count(&nodeTunnelCount).Error; err != nil {
		return err
	}
	if int(nodeTunnelCount) >= node.MaxTunnels {
		return fmt.Errorf("node tunnel quota exceeded")
	}

	metrics, ok, err := nodeMetricsService.Get(node.ID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("node metrics unavailable")
	}
	cpuThreshold := 90.0
	memThreshold := 90.0
	if node.IsFreeNode {
		cpuThreshold = 85.0
		memThreshold = 85.0
	}
	if metrics.CPUPct > cpuThreshold || metrics.MemPct > memThreshold {
		return fmt.Errorf("node overloaded")
	}

	if node.MaxConcurrencyPerTunnel > 0 {
		var sum int64
		raw := `
SELECT COALESCE(SUM(p.max_tunnel_concurrency), 0) AS total
FROM vh_tunnels t
JOIN vh_user_memberships um ON um.user_id = t.user_id AND um.deleted_at IS NULL
JOIN vh_membership_plans p ON p.id = um.plan_id AND p.deleted_at IS NULL
WHERE t.node_id = ? AND t.deleted_at IS NULL AND t.status = ?
`
		if err := database.DB.Raw(raw, tunnel.NodeID, models.TunnelStatusActive).Scan(&sum).Error; err != nil {
			return err
		}
		limit := int64(node.MaxTunnels) * int64(node.MaxConcurrencyPerTunnel)
		newTotal := sum + int64(plan.MaxTunnelConcurrency)
		if newTotal > limit {
			if node.IsFreeNode {
				if newTotal > int64(float64(limit)*1.5) {
					return fmt.Errorf("node theoretical load exceeded")
				}
			} else {
				return fmt.Errorf("node theoretical load exceeded")
			}
		}
	}

	tunnel.UserID = userID
	tunnel.Status = models.TunnelStatusActive
	return database.DB.Create(tunnel).Error
}

// UpdateTunnel 更新隧道
func (s *TunnelService) UpdateTunnel(id uint, updates map[string]interface{}) error {
	// 如果禁用了隧道，强制设置在线状态为 false
	if status, ok := updates["status"]; ok {
		// 处理 string 类型
		if statusStr, ok := status.(string); ok && statusStr == "disabled" {
			updates["is_online"] = false
		}
		// 处理 TunnelStatus 类型
		if statusEnum, ok := status.(models.TunnelStatus); ok && statusEnum == models.TunnelStatusDisabled {
			updates["is_online"] = false
		}
	}
	return database.DB.Model(&models.Tunnel{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteTunnel 删除隧道
func (s *TunnelService) DeleteTunnel(id uint) error {
	return database.DB.Delete(&models.Tunnel{}, id).Error
}

// UpdateTunnelStatus 更新隧道在线状态
func (s *TunnelService) UpdateTunnelStatus(id uint, isOnline bool) error {
	return database.DB.Model(&models.Tunnel{}).Where("id = ?", id).Update("is_online", isOnline).Error
}

type TunnelStats struct {
	Total    int64 `json:"total"`
	Active   int64 `json:"active"`
	Online   int64 `json:"online"`
	Offline  int64 `json:"offline"`
	TypeTCP  int64 `json:"type_tcp"`
	TypeUDP  int64 `json:"type_udp"`
	TypeHTTP int64 `json:"type_http"`
}

// GetTunnelStats 获取隧道统计信息
func (s *TunnelService) GetTunnelStats() (*TunnelStats, error) {
	var stats TunnelStats
	db := database.DB.Model(&models.Tunnel{})

	if err := db.Count(&stats.Total).Error; err != nil {
		return nil, err
	}
	if err := db.Where("status = ?", models.TunnelStatusActive).Count(&stats.Active).Error; err != nil {
		return nil, err
	}
	if err := db.Where("is_online = ?", true).Count(&stats.Online).Error; err != nil {
		return nil, err
	}
	stats.Offline = stats.Total - stats.Online

	if err := db.Where("type = ?", "tcp").Count(&stats.TypeTCP).Error; err != nil {
		return nil, err
	}
	if err := db.Where("type = ?", "udp").Count(&stats.TypeUDP).Error; err != nil {
		return nil, err
	}
	if err := db.Where("type = ?", "http").Count(&stats.TypeHTTP).Error; err != nil {
		return nil, err
	}

	return &stats, nil
}
