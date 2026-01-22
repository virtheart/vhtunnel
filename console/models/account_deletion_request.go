package models

import "time"

type AccountDeletionStatus string

const (
	AccountDeletionStatusPending  AccountDeletionStatus = "pending"
	AccountDeletionStatusApproved AccountDeletionStatus = "approved"
	AccountDeletionStatusRejected AccountDeletionStatus = "rejected"
	AccountDeletionStatusRevoked  AccountDeletionStatus = "revoked"
)

type AccountDeletionRequest struct {
	ID     uint                  `gorm:"primaryKey;autoIncrement;comment:注销申请ID" json:"id"`
	UserID uint                  `gorm:"not null;index;comment:用户ID" json:"user_id"`
	Status AccountDeletionStatus `gorm:"type:varchar(16);not null;default:'pending';index;comment:状态(pending/approved/rejected/revoked)" json:"status"`

	AgreeDeleteTunnels bool `gorm:"default:false;not null;comment:同意删除隧道信息" json:"agree_delete_tunnels"`
	AgreeDeleteTraffic bool `gorm:"default:false;not null;comment:同意删除流量信息" json:"agree_delete_traffic"`
	AgreeDeleteOther   bool `gorm:"default:false;not null;comment:同意删除其它用户相关数据" json:"agree_delete_other"`

	Reason      string `gorm:"type:varchar(255);comment:申请原因" json:"reason"`
	ConfirmText string `gorm:"type:varchar(64);not null;comment:用户确认输入" json:"confirm_text"`

	AdminID    *uint      `gorm:"index;comment:审核管理员ID" json:"admin_id,omitempty"`
	AdminName  string     `gorm:"type:varchar(64);comment:审核管理员用户名" json:"admin_name,omitempty"`
	AdminNote  string     `gorm:"type:varchar(255);comment:审核备注/驳回原因" json:"admin_note,omitempty"`
	ReviewedAt *time.Time `gorm:"comment:审核时间" json:"reviewed_at,omitempty"`
	ApprovedAt *time.Time `gorm:"comment:通过时间" json:"approved_at,omitempty"`
	RejectedAt *time.Time `gorm:"comment:驳回时间" json:"rejected_at,omitempty"`
	RevokedAt  *time.Time `gorm:"comment:撤回时间" json:"revoked_at,omitempty"`
	PurgeAt    *time.Time `gorm:"index;comment:预计清理时间" json:"purge_at,omitempty"`

	CreatedAt time.Time `gorm:"comment:提交时间" json:"created_at"`
	UpdatedAt time.Time `gorm:"comment:更新时间" json:"updated_at"`
}

func (AccountDeletionRequest) TableName() string {
	return "vh_account_deletion_requests"
}
