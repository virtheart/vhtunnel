package models

import (
	"time"
)

type NodeMetricsHistory struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	NodeID    uint      `gorm:"not null;index;comment:节点ID" json:"node_id"`
	Time      time.Time `gorm:"not null;index;comment:记录时间" json:"time"`
	ConnCount int       `gorm:"comment:连接数" json:"conn_count"`
	CPUPct    float64   `gorm:"comment:CPU使用率" json:"cpu_pct"`
	MemPct    float64   `gorm:"comment:内存使用率" json:"mem_pct"`
}

func (NodeMetricsHistory) TableName() string {
	return "vh_node_metrics_history"
}
