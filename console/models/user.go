package models

import (
	"time"
)

// User 用户模型
// 对应数据库表: vh_users
// 使用 GORM ORM 映射到数据库表
type User struct {
	// ID 用户主键
	// 自增主键，唯一标识一个用户
	ID uint `gorm:"primaryKey;autoIncrement" json:"id"`

	// Username 用户名
	// 唯一索引，不能重复
	// 用于用户登录
	Username string `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"`

	// Password 密码
	// bcrypt 哈希存储，不可逆加密
	// 使用 json:"-" 防止密码在 API 响应中返回
	Password string `gorm:"type:varchar(255);not null" json:"-"`

	// Email 邮箱
	// 唯一索引，不能重复
	// 可用于找回密码或通知
	Email string `gorm:"type:varchar(128);uniqueIndex" json:"email"`

	// Role 角色
	// 枚举类型，可选值: admin（管理员），user（普通用户）
	// 默认值: user
	Role string `gorm:"type:enum('admin','user');default:'user';not null" json:"role"`

	// MembershipType 会员类型
	// 枚举类型，可选值: free（免费），premium（付费）
	// 默认值: free
	// free 用户: 最多创建 10 条代理规则
	// premium 用户: 不限制代理规则数量
	MembershipType string `gorm:"type:enum('free','premium');default:'free';not null" json:"membership_type"`

	// QuotaUsed 已使用配额
	// 用户当前已创建的代理规则数量
	// 每创建一条代理规则，此字段加 1
	QuotaUsed int `gorm:"default:0;not null" json:"quota_used"`

	// QuotaLimit 配额限制
	// 用户允许创建的最大代理规则数量
	// 0 表示无限制（premium 用户）
	// 默认值: 10（free 用户）
	QuotaLimit int `gorm:"default:10;not null" json:"quota_limit"`

	// Status 状态
	// 枚举类型，可选值: active（正常），disabled（禁用）
	// 默认值: active
	// disabled 用户不能登录
	Status string `gorm:"type:enum('active','disabled');default:'active';not null" json:"status"`

	// CreatedAt 创建时间
	// 自动记录用户创建时间
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	// UpdatedAt 更新时间
	// 自动记录用户最后更新时间
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定数据库表名
// GORM 默认使用结构体名的复数形式
// 使用此方法自定义表名
// 返回: "vh_users"
func (User) TableName() string {
	return "vh_users"
}
