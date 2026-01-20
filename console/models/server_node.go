package models

import (
	"time"

	"gorm.io/gorm"
)

// NodeStatus 节点状态
type NodeStatus string

const (
	NodeStatusOnline  NodeStatus = "online"
	NodeStatusOffline NodeStatus = "offline"
	NodeStatusMaintenance NodeStatus = "maintenance"
)

// ServerNode 服务端节点模型
type ServerNode struct {
	ID          uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string         `gorm:"type:varchar(64);uniqueIndex;not null" json:"name"`
	IP          string         `gorm:"type:varchar(64);not null" json:"ip"`
	BindPort    int            `gorm:"not null" json:"bind_port"` // 服务端监听端口 (bind_port)
	Token       string         `gorm:"type:varchar(128);not null" json:"-"` // 节点认证Token
	Region      string         `gorm:"type:varchar(32)" json:"region"`
	Status      NodeStatus     `gorm:"type:varchar(16);default:'offline'" json:"status"`
	Description string         `gorm:"type:varchar(255)" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ServerNode) TableName() string {
	return "vh_server_nodes"
}
