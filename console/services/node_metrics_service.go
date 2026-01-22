package services

import (
	"context"
	"strconv"
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type NodeMetrics struct {
	CPUPct    float64
	MemPct    float64
	ConnCount int
	UpdatedAt time.Time
}

type NodeMetricsService struct{}

func NewNodeMetricsService() *NodeMetricsService {
	return &NodeMetricsService{}
}

func (s *NodeMetricsService) Set(nodeID uint, metrics *NodeMetrics, ttl time.Duration) error {
	if database.RDB == nil {
		return nil
	}
	key := s.key(nodeID)
	values := map[string]string{
		"cpu_pct":         strconv.FormatFloat(metrics.CPUPct, 'f', 2, 64),
		"mem_pct":         strconv.FormatFloat(metrics.MemPct, 'f', 2, 64),
		"conn_count":      strconv.Itoa(metrics.ConnCount),
		"updated_at_unix": strconv.FormatInt(time.Now().Unix(), 10),
	}
	ctx := context.Background()
	if err := database.RDB.HSet(ctx, key, values).Err(); err != nil {
		return err
	}
	if ttl > 0 {
		_ = database.RDB.Expire(ctx, key, ttl).Err()
	}
	return nil
}

func (s *NodeMetricsService) Get(nodeID uint) (*NodeMetrics, bool, error) {
	if database.RDB == nil {
		return nil, false, nil
	}
	key := s.key(nodeID)
	m, err := database.RDB.HGetAll(context.Background(), key).Result()
	if err != nil || len(m) == 0 {
		return nil, false, nil
	}
	out := &NodeMetrics{}
	if v := m["cpu_pct"]; v != "" {
		out.CPUPct, _ = strconv.ParseFloat(v, 64)
	}
	if v := m["mem_pct"]; v != "" {
		out.MemPct, _ = strconv.ParseFloat(v, 64)
	}
	if v := m["conn_count"]; v != "" {
		out.ConnCount, _ = strconv.Atoi(v)
	}
	if v := m["updated_at_unix"]; v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			out.UpdatedAt = time.Unix(n, 0)
		}
	}
	return out, true, nil
}

func (s *NodeMetricsService) key(nodeID uint) string {
	return "node_metrics:" + strconv.FormatUint(uint64(nodeID), 10)
}

func (s *NodeMetricsService) RecordHistory(nodeID uint, metrics *NodeMetrics) error {
	// 记录到数据库
	history := models.NodeMetricsHistory{
		NodeID:    nodeID,
		Time:      time.Now().Truncate(time.Minute),
		ConnCount: metrics.ConnCount,
		CPUPct:    metrics.CPUPct,
		MemPct:    metrics.MemPct,
	}
	return database.DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "node_id"}, {Name: "time"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"conn_count": gorm.Expr("GREATEST(conn_count, ?)", metrics.ConnCount),
			"cpu_pct":    gorm.Expr("GREATEST(cpu_pct, ?)", metrics.CPUPct),
			"mem_pct":    gorm.Expr("GREATEST(mem_pct, ?)", metrics.MemPct),
		}),
	}).Create(&history).Error
}

func (s *NodeMetricsService) GetHistory(nodeID uint, duration time.Duration) ([]models.NodeMetricsHistory, error) {
	var history []models.NodeMetricsHistory
	startTime := time.Now().Add(-duration)
	err := database.DB.Where("node_id = ? AND time > ?", nodeID, startTime).Order("time asc").Find(&history).Error
	return history, err
}
