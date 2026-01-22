package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type UserOperationLog struct {
	ID         uint      `gorm:"primaryKey;autoIncrement;comment:用户操作日志ID" json:"id"`
	UserID     uint      `gorm:"not null;index;comment:用户ID" json:"user_id"`
	Username   string    `gorm:"type:varchar(64);index;comment:用户名" json:"username"`
	Method     string    `gorm:"type:varchar(16);comment:HTTP方法" json:"method"`
	Path       string    `gorm:"type:varchar(255);comment:请求路径" json:"path"`
	Route      string    `gorm:"type:varchar(255);index;comment:路由模板" json:"route"`
	StatusCode int       `gorm:"index;comment:HTTP状态码" json:"status_code"`
	LatencyMs  int64     `gorm:"comment:耗时毫秒" json:"latency_ms"`
	RequestID  string    `gorm:"type:varchar(64);index;comment:请求ID" json:"request_id"`
	IP         string    `gorm:"type:varchar(45);comment:IP" json:"ip"`
	UserAgent  string    `gorm:"type:varchar(255);comment:User-Agent" json:"user_agent"`
	ParamsJSON string    `gorm:"type:longtext;comment:脱敏参数JSON" json:"params_json"`
	CreatedAt  time.Time `gorm:"comment:创建时间" json:"created_at"`
}

func (UserOperationLog) TableName() string {
	return "vh_user_operation_logs"
}

func (l *UserOperationLog) BeforeUpdate(tx *gorm.DB) error {
	return errors.New("user operation log is immutable")
}

func (l *UserOperationLog) BeforeDelete(tx *gorm.DB) error {
	return errors.New("user operation log is immutable")
}
