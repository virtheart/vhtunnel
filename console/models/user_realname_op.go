package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type RealnameOperatorType string

const (
	RealnameOperatorTypeUser   RealnameOperatorType = "user"
	RealnameOperatorTypeAdmin  RealnameOperatorType = "admin"
	RealnameOperatorTypeSystem RealnameOperatorType = "system"
)

type UserRealnameOp struct {
	ID           uint                 `gorm:"primaryKey;autoIncrement;comment:实名认证操作记录ID" json:"id"`
	UserID       uint                 `gorm:"not null;index;comment:用户ID" json:"user_id"`
	RealnameID   uint                 `gorm:"not null;index;comment:实名认证ID" json:"realname_id"`
	Operation    string               `gorm:"type:varchar(32);not null;index;comment:操作类型" json:"operation"`
	OperatorType RealnameOperatorType `gorm:"type:varchar(16);not null;index;comment:操作者类型(user/admin/system)" json:"operator_type"`
	OperatorID   *uint                `gorm:"index;comment:操作者ID" json:"operator_id"`
	OperatorName string               `gorm:"type:varchar(64);comment:操作者用户名" json:"operator_name"`
	IP           string               `gorm:"type:varchar(45);comment:IP" json:"ip"`
	UserAgent    string               `gorm:"type:varchar(255);comment:User-Agent" json:"user_agent"`
	RequestID    string               `gorm:"type:varchar(64);index;comment:请求ID" json:"request_id"`
	SnapshotJSON string               `gorm:"type:longtext;comment:脱敏快照JSON" json:"snapshot_json"`
	CreatedAt    time.Time            `gorm:"comment:创建时间" json:"created_at"`
}

func (UserRealnameOp) TableName() string {
	return "vh_user_realname_ops"
}

func (o *UserRealnameOp) BeforeUpdate(tx *gorm.DB) error {
	return errors.New("realname op record is immutable")
}

func (o *UserRealnameOp) BeforeDelete(tx *gorm.DB) error {
	return errors.New("realname op record is immutable")
}
