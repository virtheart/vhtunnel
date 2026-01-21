package models

import (
	"time"

	"gorm.io/gorm"
)

type UserMembership struct {
	ID        uint           `gorm:"primaryKey;autoIncrement;comment:主键ID" json:"id"`
	UserID    uint           `gorm:"not null;uniqueIndex;comment:用户ID" json:"user_id"`
	PlanID    uint           `gorm:"not null;index;comment:套餐ID" json:"plan_id"`
	ExpireAt  *time.Time     `gorm:"comment:过期时间" json:"expire_at"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`

	Plan MembershipPlan `gorm:"foreignKey:PlanID" json:"plan"`
}

func (UserMembership) TableName() string {
	return "vh_user_memberships"
}
