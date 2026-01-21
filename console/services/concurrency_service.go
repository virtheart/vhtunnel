package services

import (
	"context"
	"strconv"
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
	val, err := database.RDB.Get(context.Background(), s.userKey(userID)).Result()
	if err != nil {
		return 0, nil
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return 0, nil
	}
	return n, nil
}

func (s *ConcurrencyService) userKey(userID uint) string {
	return "user_concurrency:" + strconv.FormatUint(uint64(userID), 10)
}
