package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type AdminOperationLog struct {
	ID            uint      `gorm:"primaryKey;autoIncrement;comment:管理员操作日志ID" json:"id"`
	AdminID       uint      `gorm:"not null;index;comment:管理员ID" json:"admin_id"`
	AdminUsername string    `gorm:"type:varchar(64);index;comment:管理员用户名" json:"admin_username"`
	Method        string    `gorm:"type:varchar(16);comment:HTTP方法" json:"method"`
	Path          string    `gorm:"type:varchar(255);comment:请求路径" json:"path"`
	Route         string    `gorm:"type:varchar(255);index;comment:路由模板" json:"route"`
	StatusCode    int       `gorm:"index;comment:HTTP状态码" json:"status_code"`
	LatencyMs     int64     `gorm:"comment:耗时毫秒" json:"latency_ms"`
	RequestID     string    `gorm:"type:varchar(64);index;comment:请求ID" json:"request_id"`
	IP            string    `gorm:"type:varchar(45);comment:IP" json:"ip"`
	UserAgent     string    `gorm:"type:varchar(255);comment:User-Agent" json:"user_agent"`
	ParamsJSON    string    `gorm:"type:longtext;comment:脱敏参数JSON" json:"params_json"`
	CreatedAt     time.Time `gorm:"comment:创建时间" json:"created_at"`
}

func (AdminOperationLog) TableName() string {
	return "vh_admin_operation_logs"
}

func (l *AdminOperationLog) BeforeUpdate(tx *gorm.DB) error {
	return errors.New("admin operation log is immutable")
}

func (l *AdminOperationLog) BeforeDelete(tx *gorm.DB) error {
	return errors.New("admin operation log is immutable")
}

