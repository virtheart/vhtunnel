package database

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"vhtunnel/console/config"
)

// RedisClient 全局 Redis 客户端实例
// 所有 Redis 操作都使用此实例
var RedisClient *redis.Client

// InitRedis 初始化 Redis 连接
// 参数:
//   - cfg: Redis 配置
//
// 返回:
//   - error: 连接失败时返回错误
//
// 说明:
//  1. 创建 Redis 客户端实例
//  2. 配置连接参数（地址、密码、数据库等）
//  3. 配置连接池
//  4. 测试连接是否成功
//  5. 保存到全局 RedisClient 变量中
//
// 用途:
//   - 存储 JWT Token 黑名单
//   - 缓存用户信息
//   - 存储会话信息
//   - 限流控制
func InitRedis(cfg *config.RedisConfig) error {
	// 创建 Redis 客户端
	// 使用配置参数初始化客户端
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port), // Redis 服务器地址，格式: host:port
		Password: cfg.Password,                             // 密码，如果没有密码则留空
		DB:       cfg.DB,                                   // 使用的数据库编号（0-15）
		PoolSize: cfg.PoolSize,                             // 连接池大小
	})

	// 创建带超时的上下文
	// 5秒内必须完成连接测试，否则超时
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel() // 确保上下文被取消，避免资源泄漏

	// 测试连接
	// 发送 PING 命令测试 Redis 是否可用
	if err := client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("connect redis failed: %w", err)
	}

	// 保存到全局变量
	// 其他包可以通过 database.RedisClient 访问 Redis
	RedisClient = client

	return nil
}
