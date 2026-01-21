package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type TrafficService struct {
	db  *gorm.DB
	rdb *redis.Client
}

func NewTrafficService() *TrafficService {
	return &TrafficService{
		db:  database.DB,
		rdb: database.RDB,
	}
}

type TrafficData struct {
	TunnelID uint  `json:"tunnel_id"`
	BytesIn  int64 `json:"bytes_in"`
	BytesOut int64 `json:"bytes_out"`
}

// ReportTraffic 处理服务端上报的流量
func (s *TrafficService) ReportTraffic(data []TrafficData) error {
	ctx := context.Background()
	pipe := s.rdb.Pipeline()

	now := time.Now()
	liveTTL := 5 * time.Minute

	for _, d := range data {
		if d.BytesIn == 0 && d.BytesOut == 0 {
			continue
		}

		// 1. 实时数据 (List)
		// 存储格式: JSON {timestamp, in, out}
		liveData := map[string]interface{}{
			"time": now.Unix(),
			"in":   d.BytesIn,
			"out":  d.BytesOut,
		}
		jsonBytes, _ := json.Marshal(liveData)
		liveKey := fmt.Sprintf("tunnel:live:%d", d.TunnelID)

		pipe.RPush(ctx, liveKey, string(jsonBytes))
		pipe.LTrim(ctx, liveKey, -60, -1) // 保留最后60个点 (3秒一个点的话就是3分钟，如果是1秒一个点就是1分钟)
		pipe.Expire(ctx, liveKey, liveTTL)

		// 2. 缓冲数据 (Hash: tunnel_id -> {in, out})
		// 用于定时同步到 MySQL
		bufferKey := "tunnel:traffic:buffer"
		fieldIn := fmt.Sprintf("%d:in", d.TunnelID)
		fieldOut := fmt.Sprintf("%d:out", d.TunnelID)

		pipe.HIncrBy(ctx, bufferKey, fieldIn, d.BytesIn)
		pipe.HIncrBy(ctx, bufferKey, fieldOut, d.BytesOut)
	}

	_, err := pipe.Exec(ctx)
	return err
}

// SyncToDB 将缓冲区的流量同步到数据库 (每分钟调用一次)
func (s *TrafficService) SyncToDB() {
	ctx := context.Background()
	bufferKey := "tunnel:traffic:buffer"

	// 1. 获取并清空缓冲区 (原子操作不可行，只能先取后删，或者用Lua。这里简化处理：先GetAll，再Del)
	// 为了不丢失数据，建议使用 Rename 方式
	processingKey := fmt.Sprintf("tunnel:traffic:processing:%d", time.Now().UnixNano())

	// 如果 Key 不存在，Rename 会报错，先检查
	n, err := s.rdb.Exists(ctx, bufferKey).Result()
	if err != nil || n == 0 {
		return
	}

	if err := s.rdb.Rename(ctx, bufferKey, processingKey).Err(); err != nil {
		log.Printf("Failed to rename traffic buffer: %v", err)
		return
	}

	// 2. 读取数据
	data, err := s.rdb.HGetAll(ctx, processingKey).Result()
	if err != nil {
		log.Printf("Failed to read traffic buffer: %v", err)
		return
	}

	// 3. 聚合数据
	// key format: "tunnelID:in" or "tunnelID:out"
	type tunnelStat struct {
		In  int64
		Out int64
	}
	stats := make(map[uint]*tunnelStat)

	for k, v := range data {
		var tunnelID uint
		var typeStr string
		_, err := fmt.Sscanf(k, "%d:%s", &tunnelID, &typeStr)
		if err != nil {
			continue
		}

		val := int64(0)
		fmt.Sscanf(v, "%d", &val)

		if _, ok := stats[tunnelID]; !ok {
			stats[tunnelID] = &tunnelStat{}
		}
		if typeStr == "in" {
			stats[tunnelID].In = val
		} else {
			stats[tunnelID].Out = val
		}
	}

	// 4. 写入数据库
	currentHour := time.Now().Truncate(time.Hour)
	for id, stat := range stats {
		if stat.In == 0 && stat.Out == 0 {
			continue
		}
		// Upsert
		err := s.db.Exec(`
			INSERT INTO vh_traffic_hourly (tunnel_id, start_time, bytes_in, bytes_out, created_at, updated_at)
			VALUES (?, ?, ?, ?, NOW(), NOW())
			ON DUPLICATE KEY UPDATE 
				bytes_in = bytes_in + VALUES(bytes_in),
				bytes_out = bytes_out + VALUES(bytes_out),
				updated_at = NOW()
		`, id, currentHour, stat.In, stat.Out).Error

		if err != nil {
			log.Printf("Failed to save traffic for tunnel %d: %v", id, err)
		}
	}

	// 5. 删除处理中的 Key
	s.rdb.Del(ctx, processingKey)
}

// StartSyncTask 启动定时同步任务
func (s *TrafficService) StartSyncTask() {
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			s.SyncToDB()
		}
	}()

	// 启动清理任务 (每天执行一次)
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			s.CleanupOldData()
		}
	}()
}

func (s *TrafficService) CleanupOldData() {
	// 删除30天前的数据
	date := time.Now().AddDate(0, 0, -30)
	s.db.Where("start_time < ?", date).Delete(&models.TrafficHourly{})
}

// GetLiveTraffic 获取实时流量 (Redis)
func (s *TrafficService) GetLiveTraffic(tunnelID uint) ([]map[string]interface{}, error) {
	ctx := context.Background()
	key := fmt.Sprintf("tunnel:live:%d", tunnelID)

	// 获取所有列表项
	items, err := s.rdb.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, item := range items {
		var data map[string]interface{}
		if err := json.Unmarshal([]byte(item), &data); err == nil {
			result = append(result, data)
		}
	}
	return result, nil
}

// GetNodeTrafficTrend 获取节点近24小时总流量趋势
func (s *TrafficService) GetNodeTrafficTrend(nodeID uint) ([]map[string]interface{}, error) {
	// 1. 获取节点下的所有 Tunnel ID
	var tunnelIDs []uint
	if err := s.db.Model(&models.Tunnel{}).Where("node_id = ?", nodeID).Pluck("id", &tunnelIDs).Error; err != nil {
		return nil, err
	}
	if len(tunnelIDs) == 0 {
		return nil, nil
	}

	startTime := time.Now().Add(-24 * time.Hour)

	// 2. 聚合查询
	rows, err := s.db.Model(&models.TrafficHourly{}).
		Select("start_time, SUM(bytes_in) as total_in, SUM(bytes_out) as total_out").
		Where("tunnel_id IN ? AND start_time >= ?", tunnelIDs, startTime).
		Group("start_time").
		Order("start_time asc").
		Rows()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var t time.Time
		var in, out int64
		if err := rows.Scan(&t, &in, &out); err == nil {
			result = append(result, map[string]interface{}{
				"time": t.Format("15:04"),
				"in":   in,
				"out":  out,
			})
		}
	}
	return result, nil
}

// GetHistoryTraffic 获取历史流量 (MySQL)
func (s *TrafficService) GetHistoryTraffic(tunnelID uint) ([]models.TrafficHourly, error) {
	var logs []models.TrafficHourly
	// 获取近24小时
	startTime := time.Now().Add(-24 * time.Hour)
	err := s.db.Where("tunnel_id = ? AND start_time >= ?", tunnelID, startTime).
		Order("start_time asc").
		Find(&logs).Error
	return logs, err
}

// GetUserTotalTraffic 获取用户近24小时总流量
func (s *TrafficService) GetUserTotalTraffic(userID uint) (int64, int64, error) {
	// 1. 获取用户的所有 Tunnel ID
	var tunnelIDs []uint
	if err := s.db.Model(&models.Tunnel{}).Where("user_id = ?", userID).Pluck("id", &tunnelIDs).Error; err != nil {
		return 0, 0, err
	}

	if len(tunnelIDs) == 0 {
		return 0, 0, nil
	}

	// 2. 聚合查询
	type Result struct {
		TotalIn  int64
		TotalOut int64
	}
	var res Result
	startTime := time.Now().Add(-24 * time.Hour)

	err := s.db.Model(&models.TrafficHourly{}).
		Select("COALESCE(SUM(bytes_in), 0) as total_in, COALESCE(SUM(bytes_out), 0) as total_out").
		Where("tunnel_id IN ? AND start_time >= ?", tunnelIDs, startTime).
		Scan(&res).Error

	return res.TotalIn, res.TotalOut, err
}

// GetUserTrafficTrend 获取用户近24小时流量趋势 (按小时聚合)
func (s *TrafficService) GetUserTrafficTrend(userID uint) ([]map[string]interface{}, error) {
	var tunnelIDs []uint
	if err := s.db.Model(&models.Tunnel{}).Where("user_id = ?", userID).Pluck("id", &tunnelIDs).Error; err != nil {
		return nil, err
	}
	if len(tunnelIDs) == 0 {
		return nil, nil
	}

	startTime := time.Now().Add(-24 * time.Hour)

	rows, err := s.db.Model(&models.TrafficHourly{}).
		Select("start_time, SUM(bytes_in) as total_in, SUM(bytes_out) as total_out").
		Where("tunnel_id IN ? AND start_time >= ?", tunnelIDs, startTime).
		Group("start_time").
		Order("start_time asc").
		Rows()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var t time.Time
		var in, out int64
		if err := rows.Scan(&t, &in, &out); err == nil {
			result = append(result, map[string]interface{}{
				"time": t.Format("15:04"),
				"in":   in,
				"out":  out,
			})
		}
	}
	return result, nil
}
