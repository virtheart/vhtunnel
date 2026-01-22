package models

import (
	"time"
)

type NodeMetricsHistory struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	NodeID    uint      `gorm:"not null;index:idx_node_time,priority:1;uniqueIndex:uniq_node_time,priority:1;comment:节点ID" json:"node_id"`
	Time      time.Time `gorm:"not null;index:idx_node_time,priority:2;uniqueIndex:uniq_node_time,priority:2;comment:记录时间" json:"time"`
	ConnCount int       `gorm:"comment:连接数" json:"conn_count"`
	CPUPct    float64   `gorm:"comment:CPU使用率" json:"cpu_pct"`
	MemPct    float64   `gorm:"comment:内存使用率" json:"mem_pct"`
}

func (NodeMetricsHistory) TableName() string {
	return "vh_node_metrics_history"
}
