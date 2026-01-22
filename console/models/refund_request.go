package models

import (
	"time"

	"gorm.io/gorm"
)

type RefundStatus string

const (
	RefundStatusPendingReview RefundStatus = "pending_review"
	RefundStatusApproved      RefundStatus = "approved"
	RefundStatusRejected      RefundStatus = "rejected"
	RefundStatusProcessing    RefundStatus = "processing"
	RefundStatusSucceeded     RefundStatus = "succeeded"
	RefundStatusFailed        RefundStatus = "failed"
)

type RefundRequest struct {
	ID                 uint           `gorm:"primaryKey;autoIncrement;comment:主键ID" json:"id"`
	RequestNo          string         `gorm:"type:varchar(64);uniqueIndex;not null;comment:退款请求号" json:"request_no"`
	UserID             uint           `gorm:"not null;index;comment:用户ID" json:"user_id"`
	OrderID            uint           `gorm:"not null;index;comment:订单ID" json:"order_id"`
	RequestedAmount    int            `gorm:"not null;default:0;comment:申请退款金额(分)" json:"requested_amount"`
	ApprovedAmount     int            `gorm:"not null;default:0;comment:同意退款金额(分)" json:"approved_amount"`
	Reason             string         `gorm:"type:varchar(255);comment:申请原因" json:"reason"`
	AdminNote          string         `gorm:"type:varchar(255);comment:管理员备注" json:"admin_note"`
	Status             RefundStatus   `gorm:"type:varchar(32);not null;default:'pending_review';index;comment:退款状态" json:"status"`
	AlipayTradeNo      string         `gorm:"type:varchar(128);comment:支付宝交易号" json:"alipay_trade_no"`
	AlipayOutRequestNo string         `gorm:"type:varchar(64);comment:支付宝退款请求号" json:"alipay_out_request_no"`
	ErrorMsg           string         `gorm:"type:varchar(255);comment:失败原因" json:"error_msg"`
	CreatedAt          time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`

	User  User  `gorm:"foreignKey:UserID" json:"user"`
	Order Order `gorm:"foreignKey:OrderID" json:"order"`
}

func (RefundRequest) TableName() string {
	return "vh_refund_requests"
}
