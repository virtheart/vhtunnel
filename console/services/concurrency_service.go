package services

import (
	"context"
	"strconv"
	"strings"
	"time"
	"vhtunnel/console/database"
)

type ConcurrencyService struct{}

func NewConcurrencyService() *ConcurrencyService {
	return &ConcurrencyService{}
}

func (s *ConcurrencyService) GetUserConcurrency(userID uint) (int, error) {
	if database.RDB == nil {
		return 0, nil
	}
	// Redis Hash: nodeID -> count
	// Sum all values
	m, err := database.RDB.HGetAll(context.Background(), s.userKey(userID)).Result()
	if err != nil {
		return 0, nil
	}

	now := time.Now().Unix()
	total := 0
	for field, v := range m {
		if !strings.HasPrefix(field, "c:") {
			continue
		}
		nodeIDStr := strings.TrimPrefix(field, "c:")
		tsStr := m["t:"+nodeIDStr]
		if tsStr == "" {
			continue
		}
		ts, err := strconv.ParseInt(tsStr, 10, 64)
		if err != nil || now-ts > 30 {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			continue
		}
		total += n
	}
	return total, nil
}

func (s *ConcurrencyService) UpdateNodeConcurrency(nodeID uint, counts map[uint]int64) error {
	if database.RDB == nil {
		return nil
	}
	ctx := context.Background()
	pipe := database.RDB.Pipeline()

	nodeIDStr := strconv.FormatUint(uint64(nodeID), 10)
	tsStr := strconv.FormatInt(time.Now().Unix(), 10)

	for userID, count := range counts {
		key := s.userKey(userID)
		pipe.HSet(ctx, key, "c:"+nodeIDStr, count, "t:"+nodeIDStr, tsStr)
		pipe.Expire(ctx, key, 60*time.Second)
	}

	_, err := pipe.Exec(ctx)
	return err
}

func (s *ConcurrencyService) userKey(userID uint) string {
	return "user_concurrency:" + strconv.FormatUint(uint64(userID), 10)
}
