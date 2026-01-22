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
	UserStatusDeleting UserStatus = "deleting" // 注销中
)

// User 用户模型
type User struct {
	ID             uint           `gorm:"primaryKey;autoIncrement;comment:用户ID" json:"id"`
	Username       string         `gorm:"type:varchar(32);uniqueIndex;not null;comment:用户名" json:"username"`
	Password       string         `gorm:"type:varchar(128);not null;comment:密码(加密)" json:"-"`
	Email          string         `gorm:"type:varchar(128);uniqueIndex;comment:邮箱" json:"email"`
	Nickname       string         `gorm:"type:varchar(64);comment:昵称" json:"nickname"`
	Avatar         string         `gorm:"type:varchar(255);comment:头像" json:"avatar"`
	Mobile         string         `gorm:"type:varchar(20);index;comment:手机号" json:"mobile"`
	Gender         string         `gorm:"type:varchar(8);comment:性别" json:"gender"`
	Birthday       *time.Time     `gorm:"comment:生日" json:"birthday"`
	Country        string         `gorm:"type:varchar(32);comment:国家" json:"country"`
	Province       string         `gorm:"type:varchar(32);comment:省份" json:"province"`
	City           string         `gorm:"type:varchar(32);comment:城市" json:"city"`
	Address        string         `gorm:"type:varchar(255);comment:详细地址" json:"address"`
	EmailVerified  bool           `gorm:"default:false;not null;comment:邮箱是否已验证" json:"email_verified"`
	MobileVerified bool           `gorm:"default:false;not null;comment:手机号是否已验证" json:"mobile_verified"`
	RegisterIP     string         `gorm:"type:varchar(45);comment:注册IP" json:"register_ip"`
	LastLoginAt    *time.Time     `gorm:"comment:最后登录时间" json:"last_login_at"`
	LastLoginIP    string         `gorm:"type:varchar(45);comment:最后登录IP" json:"last_login_ip"`
	Remark         string         `gorm:"type:varchar(255);comment:备注" json:"remark"`
	Type           UserType       `gorm:"type:varchar(16);default:'user';not null;comment:用户类型(user:普通用户,admin:管理员)" json:"type"`
	Status         UserStatus     `gorm:"type:varchar(16);default:'active';not null;comment:用户状态(active:正常,disabled:禁用)" json:"status"`
	CreatedAt      time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`

	// 关联
	Tunnels []Tunnel `gorm:"foreignKey:UserID;comment:关联隧道" json:"tunnels,omitempty"`
}

func (User) TableName() string {
	return "vh_users"
}
