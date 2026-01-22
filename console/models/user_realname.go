package models

import "time"

type RealnameType string

const (
	RealnameTypePersonal RealnameType = "personal"
	RealnameTypeCompany  RealnameType = "company"
)

type RealnameStatus string

const (
	RealnameStatusUnverified RealnameStatus = "unverified"
	RealnameStatusPending    RealnameStatus = "pending"
	RealnameStatusVerified   RealnameStatus = "verified"
	RealnameStatusRejected   RealnameStatus = "rejected"
)

type UserRealname struct {
	ID     uint `gorm:"primaryKey;autoIncrement;comment:实名认证ID" json:"id"`
	UserID uint `gorm:"not null;uniqueIndex;comment:用户ID" json:"user_id"`

	Type   RealnameType   `gorm:"type:varchar(16);default:'personal';not null;comment:实名认证类型(personal/company)" json:"type"`
	Status RealnameStatus `gorm:"type:varchar(16);default:'unverified';not null;comment:实名认证状态(unverified/pending/verified/rejected)" json:"status"`

	PersonalName           string `gorm:"type:varchar(64);comment:个人姓名" json:"personal_name"`
	PersonalIDCardNoEnc    string `gorm:"type:text;comment:个人身份证号码(加密)" json:"-"`
	PersonalIDCardNoHash   string `gorm:"type:char(64);index;comment:个人身份证号码Hash(sha256)" json:"-"`
	PersonalIDCardNoMasked string `gorm:"type:varchar(32);comment:个人身份证号码(掩码)" json:"personal_id_card_no"`
	IDCardFrontURL         string `gorm:"type:varchar(255);comment:身份证正面" json:"id_card_front_url"`
	IDCardBackURL          string `gorm:"type:varchar(255);comment:身份证反面" json:"id_card_back_url"`

	CompanyName        string `gorm:"type:varchar(128);comment:企业名称" json:"company_name"`
	CreditCode         string `gorm:"type:varchar(32);comment:统一社会信用代码" json:"credit_code"`
	CompanyAddress     string `gorm:"type:varchar(255);comment:企业地址" json:"company_address"`
	BusinessLicenseURL string `gorm:"type:varchar(255);comment:营业执照" json:"business_license_url"`

	PrincipalName           string `gorm:"type:varchar(64);comment:负责人姓名" json:"principal_name"`
	PrincipalMobile         string `gorm:"type:varchar(20);comment:负责人手机号" json:"principal_mobile"`
	PrincipalIDCardNoEnc    string `gorm:"type:text;comment:负责人身份证号码(加密)" json:"-"`
	PrincipalIDCardNoHash   string `gorm:"type:char(64);index;comment:负责人身份证号码Hash(sha256)" json:"-"`
	PrincipalIDCardNoMasked string `gorm:"type:varchar(32);comment:负责人身份证号码(掩码)" json:"principal_id_card_no"`
	PrincipalIDCardFrontURL string `gorm:"type:varchar(255);comment:负责人身份证正面" json:"principal_id_card_front_url"`
	PrincipalIDCardBackURL  string `gorm:"type:varchar(255);comment:负责人身份证反面" json:"principal_id_card_back_url"`

	RejectReason      string     `gorm:"type:varchar(255);comment:驳回原因" json:"reject_reason"`
	SubmittedAt       *time.Time `gorm:"comment:提交时间" json:"submitted_at"`
	VerifiedAt        *time.Time `gorm:"comment:审核时间" json:"verified_at"`
	VerifiedByAdminID *uint      `gorm:"index;comment:审核管理员ID" json:"verified_by_admin_id"`

	CreatedAt time.Time `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time `gorm:"comment:更新时间" json:"updated_at"`

	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (UserRealname) TableName() string {
	return "vh_user_realnames"
}
