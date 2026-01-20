package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config 全局配置结构体
// 包含整个应用程序的所有配置项
// 通过配置文件加载
type Config struct {
	// Server HTTP 服务器配置
	Server ServerConfig `yaml:"server"`
	// Database MySQL 数据库配置
	Database DatabaseConfig `yaml:"database"`
	// Redis Redis 缓存配置
	Redis RedisConfig `yaml:"redis"`
	// JWT JWT 认证配置
	JWT JWTConfig `yaml:"jwt"`
	// Log 日志配置
	Log LogConfig `yaml:"log"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	// Host 监听地址
	// "0.0.0.0" 表示监听所有网卡
	// "127.0.0.1" 表示只监听本地
	Host string `yaml:"host"`
	// Port 监听端口
	Port int `yaml:"port"`
	// Mode 运行模式
	// "debug": 开发模式，输出详细日志
	// "release": 生产模式，只输出必要日志
	Mode string `yaml:"mode"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	// Host 数据库主机地址
	Host string `yaml:"host"`
	// Port 数据库端口
	Port int `yaml:"port"`
	// Username 数据库用户名
	Username string `yaml:"username"`
	// Password 数据库密码
	Password string `yaml:"password"`
	// Database 数据库名称
	Database string `yaml:"database"`
	// MaxIdleConns 最大空闲连接数
	// 连接池中保持的最大空闲连接数量
	MaxIdleConns int `yaml:"max_idle_conns"`
	// MaxOpenConns 最大打开连接数
	// 数据库允许的最大打开连接数量
	MaxOpenConns int `yaml:"max_open_conns"`
	// ConnMaxLifetime 连接最大生命周期
	// 连接存活的最长时间，超时会关闭
	// 格式: "1h", "30m", "1d" 等
	ConnMaxLifetime string `yaml:"conn_max_lifetime"`
}

// RedisConfig Redis 配置
type RedisConfig struct {
	// Host Redis 主机地址
	Host string `yaml:"host"`
	// Port Redis 端口
	Port int `yaml:"port"`
	// Password Redis 密码
	// 如果没有密码则留空
	Password string `yaml:"password"`
	// DB Redis 数据库索引
	// 0-15，默认使用 0
	DB int `yaml:"db"`
	// PoolSize 连接池大小
	// 最大连接数
	PoolSize int `yaml:"pool_size"`
}

// JWTConfig JWT 认证配置
type JWTConfig struct {
	// Secret JWT 签名密钥
	// 用于签名和验证 JWT Token
	// 生产环境必须修改为复杂的随机字符串
	Secret string `yaml:"secret"`
	// ExpireHours Token 过期时间（小时）
	// Token 生效后的有效期
	ExpireHours int `yaml:"expire_hours"`
}

// LogConfig 日志配置
type LogConfig struct {
	// Level 日志级别
	// "debug": 最详细
	// "info": 一般信息
	// "warn": 警告信息
	// "error": 只记录错误
	Level string `yaml:"level"`
	// Filename 日志文件路径
	// 日志输出到指定文件
	Filename string `yaml:"filename"`
	// MaxSize 单个日志文件最大大小（MB）
	// 超过大小后会切割日志文件
	MaxSize int `yaml:"max_size"`
	// MaxBackups 保留的旧日志文件最大数量
	// 超过数量后会删除最旧的日志文件
	MaxBackups int `yaml:"max_backups"`
	// MaxAge 保留旧日志文件的最大天数
	// 超过天数的旧日志文件会被删除
	MaxAge int `yaml:"max_age"`
}

// GlobalConfig 全局配置实例
// 应用启动后，配置会加载到此变量中
// 其他包可以通过 config.GlobalConfig 访问配置
var GlobalConfig *Config

// Load 从 YAML 文件加载配置
// 参数:
//   - configFile: 配置文件名称（例如: "console.yaml"）
//
// 返回:
//   - error: 加载失败时返回错误
//
// 说明:
//
//	支持多路径查找配置文件，按顺序尝试：
//	1. 当前目录的 configFile
//	2. 当前目录下的 config/configFile
//	3. 绝对路径
//
//	使用示例:
//	  config.Load("console.yaml")
func Load(configFile string) error {
	// 定义要尝试的路径列表
	// 按优先级排序
	possiblePaths := []string{
		// 1. 当前目录
		configFile,
		// 2. 当前目录下的 config 子目录
		filepath.Join("config", configFile),
	}

	// 依次尝试每个路径
	for _, path := range possiblePaths {
		// 检查文件是否存在
		if _, err := os.Stat(path); err == nil {
			// 文件存在，读取内容
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}

			// 解析 YAML 数据
			config := &Config{}
			if err := yaml.Unmarshal(data, config); err != nil {
				return fmt.Errorf("unmarshal config failed: %w", err)
			}

			// 保存到全局变量
			GlobalConfig = config
			return nil
		}
	}

	return fmt.Errorf("config file not found, tried: %v", possiblePaths)
}
