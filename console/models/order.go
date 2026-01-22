package models

import (
	"time"

	"gorm.io/gorm"
)

type OrderStatus string

const (
	OrderStatusPending OrderStatus = "pending"
	OrderStatusPaid    OrderStatus = "paid"
	OrderStatusFailed  OrderStatus = "failed"
	OrderStatusClosed  OrderStatus = "closed"
)

type Order struct {
	ID                   uint           `gorm:"primaryKey;autoIncrement;comment:主键ID" json:"id"`
	OrderNo              string         `gorm:"type:varchar(64);uniqueIndex;not null;comment:订单号" json:"order_no"`
	UserID               uint           `gorm:"not null;index;comment:用户ID" json:"user_id"`
	PlanID               uint           `gorm:"not null;index;comment:套餐ID" json:"plan_id"`
	Amount               int            `gorm:"not null;comment:金额(分)" json:"amount"`
	Status               OrderStatus    `gorm:"type:varchar(16);not null;default:'pending';comment:订单状态" json:"status"`
	PaymentMethod        string         `gorm:"type:varchar(32);not null;comment:支付方式" json:"payment_method"`
	TransactionID        string         `gorm:"type:varchar(128);comment:第三方流水号" json:"transaction_id"`
	ExpiresAt            *time.Time     `gorm:"index;comment:过期时间" json:"expires_at"`
	PaidAt               *time.Time     `gorm:"comment:支付时间" json:"paid_at"`
	MembershipStartAt    *time.Time     `gorm:"comment:该订单会员开始时间" json:"membership_start_at"`
	MembershipEndAt      *time.Time     `gorm:"index;comment:该订单会员结束时间" json:"membership_end_at"`
	DurationDaysSnapshot int            `gorm:"not null;default:0;comment:购买时长快照(天)" json:"duration_days_snapshot"`
	CreatedAt            time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt            time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
	User                 User           `gorm:"foreignKey:UserID" json:"user"`
	Plan                 MembershipPlan `gorm:"foreignKey:PlanID" json:"plan"`
}

func (Order) TableName() string {
	return "vh_orders"
}
