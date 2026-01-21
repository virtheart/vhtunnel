package models

import (
	"time"
)

// TrafficHourly 流量统计(按小时聚合)
type TrafficHourly struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	TunnelID  uint      `gorm:"not null;index:idx_tunnel_time,unique" json:"tunnel_id"`
	StartTime time.Time `gorm:"not null;index:idx_tunnel_time,unique;comment:统计开始时间(小时整点)" json:"start_time"`
	BytesIn   int64     `gorm:"default:0;comment:入站流量" json:"bytes_in"`
	BytesOut  int64     `gorm:"default:0;comment:出站流量" json:"bytes_out"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (TrafficHourly) TableName() string {
	return "vh_traffic_hourly"
}
