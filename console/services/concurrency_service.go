package services

import (
	"context"
	"strconv"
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

	total := 0
	for _, v := range m {
		if n, err := strconv.Atoi(v); err == nil {
			total += n
		}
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

	for userID, count := range counts {
		key := s.userKey(userID)
		pipe.HSet(ctx, key, nodeIDStr, count)
		pipe.Expire(ctx, key, 30*time.Second) // TTL to clean up stale data
	}

	_, err := pipe.Exec(ctx)
	return err
}

func (s *ConcurrencyService) userKey(userID uint) string {
	return "user_concurrency:" + strconv.FormatUint(uint64(userID), 10)
}
