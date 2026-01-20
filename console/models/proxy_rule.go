package models

import (
	"time"

	"gorm.io/gorm"
)

// ProxyType 代理类型
type ProxyType string

const (
	ProxyTypeTCP  ProxyType = "tcp"
	ProxyTypeUDP  ProxyType = "udp"
	ProxyTypeHTTP ProxyType = "http"
)

// ProxyStatus 代理状态
type ProxyStatus string

const (
	ProxyStatusActive   ProxyStatus = "active"
	ProxyStatusDisabled ProxyStatus = "disabled"
)

// ProxyRule 代理规则模型
type ProxyRule struct {
	ID         uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint           `gorm:"not null;index" json:"user_id"`
	NodeID     uint           `gorm:"not null;index" json:"node_id"`
	Name       string         `gorm:"type:varchar(64);not null;uniqueIndex" json:"name"`
	Type       ProxyType      `gorm:"type:varchar(16);not null" json:"type"`
	LocalIP    string         `gorm:"type:varchar(64);default:'127.0.0.1'" json:"local_ip"`
	LocalPort  int            `gorm:"not null" json:"local_port"`
	RemotePort int            `gorm:"not null" json:"remote_port"`     // 服务端暴露端口 (TCP/UDP)
	Domain     string         `gorm:"type:varchar(128)" json:"domain"` // 域名 (HTTP)
	Status     ProxyStatus    `gorm:"type:varchar(16);default:'active';not null" json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	User User       `gorm:"foreignKey:UserID" json:"-"`
	Node ServerNode `gorm:"foreignKey:NodeID" json:"server_node"`
}

func (ProxyRule) TableName() string {
	return "vh_proxy_rules"
}
