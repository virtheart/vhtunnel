package server

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func newRedisClient(cfg RedisConfig) (*redis.Client, error) {
	if cfg.Host == "" || cfg.Port == 0 {
		return nil, nil
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})
	if _, err := rdb.Ping(context.Background()).Result(); err != nil {
		return nil, err
	}
	return rdb, nil
}
