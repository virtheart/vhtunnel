package models

import (
	"time"

	"gorm.io/gorm"
)

// NodeStatus 节点状态
type NodeStatus string

const (
	NodeStatusOnline      NodeStatus = "online"
	NodeStatusOffline     NodeStatus = "offline"
	NodeStatusMaintenance NodeStatus = "maintenance"
)

// ServerNode 服务端节点模型
type ServerNode struct {
	ID                      uint           `gorm:"primaryKey;autoIncrement;comment:节点ID" json:"id"`
	Name                    string         `gorm:"type:varchar(64);uniqueIndex;not null;comment:节点名称" json:"name"`
	IP                      string         `gorm:"type:varchar(64);not null;comment:节点公网IP" json:"ip"`
	BindPort                int            `gorm:"not null;comment:服务端监听端口(用于客户端连接)" json:"bind_port"`
	Token                   string         `gorm:"type:varchar(128);not null;comment:节点认证Token(旧字段，待移除)" json:"-"`
	Secret                  string         `gorm:"type:varchar(128);not null;comment:节点专属密钥" json:"-"`
	Region                  string         `gorm:"type:varchar(32);comment:所属区域" json:"region"`
	Provider                string         `gorm:"type:varchar(32);comment:服务提供商(如:aliyun,tencent,volcengine)" json:"provider"`
	CPULimit                int            `gorm:"not null;default:2;comment:CPU限制(核心数)" json:"cpu_limit"`
	MemoryLimit             int            `gorm:"not null;default:2;comment:内存限制(GB)" json:"memory_limit"`
	BandwidthLimit          int            `gorm:"not null;default:5;comment:带宽限制(Mbps)" json:"bandwidth_limit"`
	MaxTunnels              int            `gorm:"not null;default:500;comment:最大隧道总数" json:"max_tunnels"`
	MaxConcurrencyPerTunnel int            `gorm:"not null;default:0;comment:单隧道并发参考值" json:"max_concurrency_per_tunnel"`
	IsFreeNode              bool           `gorm:"not null;default:true;comment:是否免费节点" json:"is_free_node"`
	Status                  NodeStatus     `gorm:"type:varchar(16);default:'offline';comment:节点状态(online:在线,offline:离线,maintenance:维护)" json:"status"`
	Description             string         `gorm:"type:varchar(255);comment:节点描述" json:"description"`
	HeartbeatAt             time.Time      `gorm:"comment:最后心跳时间" json:"heartbeat_at"`
	CreatedAt               time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt               time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt               gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

func (ServerNode) TableName() string {
	return "vh_server_nodes"
}
