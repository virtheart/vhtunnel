package models

import (
	"time"

	"gorm.io/gorm"
)

type MembershipPlan struct {
	ID                   uint           `gorm:"primaryKey;autoIncrement;comment:主键ID" json:"id"`
	Name                 string         `gorm:"type:varchar(32);uniqueIndex;not null;comment:套餐名称" json:"name"`
	Price                int            `gorm:"not null;default:0;comment:价格(分)" json:"price"`
	DurationDays         int            `gorm:"not null;default:0;comment:套餐时长(天)" json:"duration_days"`
	MaxTunnels           int            `gorm:"not null;comment:最大隧道数" json:"max_tunnels"`
	MaxTotalConcurrency  int            `gorm:"not null;comment:用户总并发限制" json:"max_total_concurrency"`
	MaxTunnelConcurrency int            `gorm:"not null;comment:单隧道并发限制" json:"max_tunnel_concurrency"`
	IsDefault            bool           `gorm:"not null;default:false;comment:是否默认套餐" json:"is_default"`
	CreatedAt            time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt            time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

func (MembershipPlan) TableName() string {
	return "vh_membership_plans"
}
