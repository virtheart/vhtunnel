package database

import (
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"vhtunnel/console/config"
)

// DB 全局 GORM 数据库实例
// 所有数据库操作都使用此实例
var DB *gorm.DB

// InitMySQL 初始化 MySQL 数据库连接
// 参数:
//   - cfg: 数据库配置
//
// 返回:
//   - error: 连接失败时返回错误
//
// 说明:
//  1. 构建数据库连接字符串（DSN）
//  2. 使用 GORM 建立数据库连接
//  3. 配置连接池参数
//  4. 保存到全局 DB 变量中
func InitMySQL(cfg *config.DatabaseConfig) error {
	// 构建 MySQL 连接字符串（DSN - Data Source Name）
	// 格式: username:password@tcp(host:port)/database?parameters
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Username, // 数据库用户名
		cfg.Password, // 数据库密码
		cfg.Host,     // 数据库主机
		cfg.Port,     // 数据库端口
		cfg.Database, // 数据库名称
	)

	// 根据配置的日志级别设置 GORM 日志级别
	var logLevel logger.LogLevel
	switch config.GlobalConfig.Log.Level {
	case "debug":
		// 开发模式：输出详细的 SQL 语句
		logLevel = logger.Info
	case "info":
		// 信息模式：只输出慢查询和错误
		logLevel = logger.Warn
	case "warn":
		// 警告模式：只输出错误
		logLevel = logger.Error
	case "error":
		// 错误模式：不输出任何日志
		logLevel = logger.Silent
	default:
		// 默认：警告模式
		logLevel = logger.Warn
	}

	// 使用 MySQL 驱动打开数据库连接
	// GORM 会自动管理连接池和事务
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel), // 设置日志级别
	})
	if err != nil {
		return fmt.Errorf("connect mysql failed: %w", err)
	}

	// 获取底层的 *sql.DB 对象
	// 用于配置连接池参数
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get sql db failed: %w", err)
	}

	// 设置连接池参数
	// MaxIdleConns: 连接池中保持的最大空闲连接数
	// 过多的空闲连接会占用资源，过少会导致频繁创建连接
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)

	// MaxOpenConns: 数据库允许的最大打开连接数
	// 防止连接数过多导致数据库压力过大
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)

	// ConnMaxLifetime: 连接的最大生命周期
	// 连接存活超过此时间后会被关闭
	// 防止长时间使用的连接出现问题
	lifetime, _ := time.ParseDuration(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxLifetime(lifetime)

	// 保存到全局变量
	// 其他包可以通过 database.DB 访问数据库
	DB = db

	return nil
}
