package server

import (
	"context"
	"fmt"
	"strconv"
	"sync/atomic"

	"github.com/redis/go-redis/v9"
)

type ConcurrencyManager struct {
	rdb        *redis.Client
	activeConn atomic.Int64
}

func NewConcurrencyManager(rdb *redis.Client) *ConcurrencyManager {
	return &ConcurrencyManager{rdb: rdb}
}

func (m *ConcurrencyManager) ActiveConnCount() int {
	return int(m.activeConn.Load())
}

func (m *ConcurrencyManager) Acquire(userID uint, tunnelID uint, userLimit int, tunnelLimit int) (func(), error) {
	if m.rdb == nil {
		m.activeConn.Add(1)
		return func() { m.activeConn.Add(-1) }, nil
	}
	if userLimit <= 0 || tunnelLimit <= 0 {
		return nil, fmt.Errorf("invalid concurrency limit")
	}

	ctx := context.Background()
	userKey := "user_concurrency:" + strconv.FormatUint(uint64(userID), 10)
	tunnelKey := "tunnel_concurrency:" + strconv.FormatUint(uint64(tunnelID), 10)

	acquireScript := redis.NewScript(`
local userKey = KEYS[1]
local tunnelKey = KEYS[2]
local userLimit = tonumber(ARGV[1])
local tunnelLimit = tonumber(ARGV[2])

local u = tonumber(redis.call('GET', userKey) or '0')
local t = tonumber(redis.call('GET', tunnelKey) or '0')

if u >= userLimit then
  return {0, u, t}
end
if t >= tunnelLimit then
  return {0, u, t}
end

u = redis.call('INCR', userKey)
t = redis.call('INCR', tunnelKey)
return {1, u, t}
`)

	res, err := acquireScript.Run(ctx, m.rdb, []string{userKey, tunnelKey}, userLimit, tunnelLimit).Result()
	if err != nil {
		return nil, err
	}
	arr, ok := res.([]interface{})
	if !ok || len(arr) < 1 {
		return nil, fmt.Errorf("invalid redis response")
	}
	allowed, _ := arr[0].(int64)
	if allowed != 1 {
		return nil, fmt.Errorf("concurrency limit exceeded")
	}
	m.activeConn.Add(1)

	release := func() {
		defer m.activeConn.Add(-1)
		releaseScript := redis.NewScript(`
local userKey = KEYS[1]
local tunnelKey = KEYS[2]
local u = tonumber(redis.call('DECR', userKey) or '0')
local t = tonumber(redis.call('DECR', tunnelKey) or '0')
if u < 0 then redis.call('SET', userKey, 0) end
if t < 0 then redis.call('SET', tunnelKey, 0) end
return 1
`)
		_, _ = releaseScript.Run(ctx, m.rdb, []string{userKey, tunnelKey}).Result()
	}

	return release, nil
}
