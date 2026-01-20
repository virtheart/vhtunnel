package models

import (
	"time"

	"gorm.io/gorm"
)

// UserType 用户类型
type UserType string

const (
	UserTypeUser  UserType = "user"  // 普通用户
	UserTypeAdmin UserType = "admin" // 管理员
)

// UserStatus 用户状态
type UserStatus string

const (
	UserStatusActive   UserStatus = "active"   // 正常
	UserStatusDisabled UserStatus = "disabled" // 禁用
)

// User 用户模型
type User struct {
	ID        uint           `gorm:"primaryKey;autoIncrement;comment:用户ID" json:"id"`
	Username  string         `gorm:"type:varchar(32);uniqueIndex;not null;comment:用户名" json:"username"`
	Password  string         `gorm:"type:varchar(128);not null;comment:密码(加密)" json:"-"`
	Email     string         `gorm:"type:varchar(128);uniqueIndex;comment:邮箱" json:"email"`
	Type      UserType       `gorm:"type:varchar(16);default:'user';not null;comment:用户类型(user:普通用户,admin:管理员)" json:"type"`
	Status    UserStatus     `gorm:"type:varchar(16);default:'active';not null;comment:用户状态(active:正常,disabled:禁用)" json:"status"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`

	// 关联
	Tunnels []Tunnel `gorm:"foreignKey:UserID;comment:关联隧道" json:"tunnels,omitempty"`
}

func (User) TableName() string {
	return "vh_users"
}
