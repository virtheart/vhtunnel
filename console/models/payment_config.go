package models

import (
	"time"

	"gorm.io/gorm"
)

type PaymentConfig struct {
	ID         uint           `gorm:"primaryKey;autoIncrement;comment:主键ID" json:"id"`
	Provider   string         `gorm:"type:varchar(32);uniqueIndex;not null;comment:渠道标识" json:"provider"`
	ConfigJSON string         `gorm:"type:longtext;not null;comment:配置JSON" json:"config_json"`
	IsEnabled  bool           `gorm:"not null;default:false;comment:是否启用" json:"is_enabled"`
	CreatedAt  time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

func (PaymentConfig) TableName() string {
	return "vh_payment_configs"
}
