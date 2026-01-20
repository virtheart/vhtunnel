package services

import (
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
