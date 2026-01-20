package models

import (
	"time"

	"gorm.io/gorm"
)

// TunnelType 隧道类型
type TunnelType string

const (
	TunnelTypeTCP  TunnelType = "tcp"
	TunnelTypeUDP  TunnelType = "udp"
	TunnelTypeHTTP TunnelType = "http"
)

// TunnelStatus 隧道状态
type TunnelStatus string

const (
	TunnelStatusActive   TunnelStatus = "active"
	TunnelStatusDisabled TunnelStatus = "disabled"
)

// Tunnel 隧道模型
type Tunnel struct {
	ID         uint           `gorm:"primaryKey;autoIncrement;comment:隧道ID" json:"id"`
	UserID     uint           `gorm:"not null;index;comment:所属用户ID" json:"user_id"`
	NodeID     uint           `gorm:"not null;index;comment:所属服务器节点ID" json:"node_id"`
	Name       string         `gorm:"type:varchar(64);uniqueIndex;not null;comment:隧道名称" json:"name"`
	Type       TunnelType     `gorm:"type:varchar(16);not null;comment:隧道类型(tcp/udp/http)" json:"type"`
	LocalIP    string         `gorm:"type:varchar(64);default:'127.0.0.1';comment:本地IP" json:"local_ip"`
	LocalPort  int            `gorm:"not null;comment:本地端口" json:"local_port"`
	RemotePort int            `gorm:"not null;comment:远程端口(服务端暴露端口)" json:"remote_port"`
	Domain     string         `gorm:"type:varchar(128);comment:绑定域名(HTTP类型)" json:"domain"`
	Status     TunnelStatus   `gorm:"type:varchar(16);default:'active';not null;comment:状态(active:启用,disabled:禁用)" json:"status"`
	IsOnline   bool           `gorm:"default:false;comment:是否在线" json:"is_online"` // 新增在线状态字段
	CreatedAt  time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`

	// 关联
	User User       `gorm:"foreignKey:UserID;comment:关联用户" json:"-"`
	Node ServerNode `gorm:"foreignKey:NodeID;comment:关联节点" json:"server_node"`
}

func (Tunnel) TableName() string {
	return "vh_tunnels"
}
