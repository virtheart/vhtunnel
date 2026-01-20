package models

import (
	"time"

	"gorm.io/gorm"
)

// UserType 用户类型
type UserType string

const (
	UserTypeFree    UserType = "free"
	UserTypePremium UserType = "premium"
	UserTypeAdmin   UserType = "admin"
)

// UserStatus 用户状态
type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusDisabled UserStatus = "disabled"
)

// User 用户模型
type User struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string         `gorm:"type:varchar(32);uniqueIndex;not null" json:"username"`
	Password  string         `gorm:"type:varchar(128);not null" json:"-"` // 不返回密码
	Email     string         `gorm:"type:varchar(128);uniqueIndex" json:"email"`
	Type      UserType       `gorm:"type:varchar(16);default:'free';not null" json:"type"`
	Status    UserStatus     `gorm:"type:varchar(16);default:'active';not null" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	ProxyRules []ProxyRule `gorm:"foreignKey:UserID" json:"proxy_rules,omitempty"`
}

func (User) TableName() string {
	return "vh_users"
}
