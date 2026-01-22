package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// GlobalConfig 全局配置实例
var GlobalConfig Config

// Config 总配置结构
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	JWT      JWTConfig      `yaml:"jwt"`
	Security SecurityConfig `yaml:"security"`
	Log      LogConfig      `yaml:"log"`
	CORS     CORSConfig     `yaml:"cors"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host       string `yaml:"host"`
	Port       int    `yaml:"port"`
	Mode       string `yaml:"mode"`        // debug, release
	NodeSecret string `yaml:"node_secret"` // 节点注册密钥
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	Username        string        `yaml:"username"`
	Password        string        `yaml:"password"`
	Database        string        `yaml:"database"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
	PoolSize int    `yaml:"pool_size"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret             string `yaml:"secret"`
	ExpireHours        int    `yaml:"expire_hours"`
	RefreshExpireHours int    `yaml:"refresh_expire_hours"`
}

type SecurityConfig struct {
	FieldEncryptKey string `yaml:"field_encrypt_key"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `yaml:"level"`
	Filename   string `yaml:"filename"`
	MaxSize    int    `yaml:"max_size"`
	MaxBackups int    `yaml:"max_backups"`
	MaxAge     int    `yaml:"max_age"`
}

// CORSConfig 跨域配置
type CORSConfig struct {
	Enable           bool     `yaml:"enable"`
	AllowOrigins     []string `yaml:"allow_origins"`
	AllowMethods     []string `yaml:"allow_methods"`
	AllowHeaders     []string `yaml:"allow_headers"`
	ExposeHeaders    []string `yaml:"expose_headers"`
	AllowCredentials bool     `yaml:"allow_credentials"`
	MaxAge           int      `yaml:"max_age"`
}

// Load 加载配置文件
func Load(configFile string) error {
	// 尝试在当前目录查找
	paths := []string{
		configFile,
		filepath.Join("config", configFile),
		filepath.Join("..", "config", configFile),
	}

	var data []byte
	var err error
	var foundPath string

	for _, p := range paths {
		if _, e := os.Stat(p); e == nil {
			data, err = os.ReadFile(p)
			if err == nil {
				foundPath = p
				break
			}
		}
	}

	if foundPath == "" {
		return fmt.Errorf("config file %s not found in paths: %v", configFile, paths)
	}

	// 解析 YAML
	err = yaml.Unmarshal(data, &GlobalConfig)
	if err != nil {
		return fmt.Errorf("failed to unmarshal config: %v", err)
	}

	// 处理默认值或类型转换
	if GlobalConfig.Database.ConnMaxLifetime == 0 {
		GlobalConfig.Database.ConnMaxLifetime = time.Hour
	}

	fmt.Printf("Config loaded from: %s\n", foundPath)
	return nil
}
