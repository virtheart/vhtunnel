package database

import (
	"fmt"
	"log"

	"vhtunnel/console/config"
	"vhtunnel/console/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库连接
var DB *gorm.DB

var ErrNotFound = gorm.ErrRecordNotFound

// InitMySQL 初始化 MySQL 连接
func InitMySQL(cfg *config.DatabaseConfig) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
	)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to mysql: %v", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	// 设置连接池
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// 自动迁移数据库结构
	err = DB.AutoMigrate(
		&models.User{},
		&models.ServerNode{},
		&models.Tunnel{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate database: %v", err)
	}

	// 初始化种子数据
	if err := seedData(); err != nil {
		return fmt.Errorf("failed to seed data: %v", err)
	}

	log.Println("MySQL initialized successfully")
	return nil
}

func seedData() error {
	// 1. 初始化管理员账号
	var adminCount int64
	DB.Model(&models.User{}).Where("username = ?", "admin").Count(&adminCount)
	if adminCount == 0 {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		admin := models.User{
			Username: "admin",
			Password: string(hashedPassword),
			Email:    "admin@vhtunnel.com",
			Type:     models.UserTypeAdmin,
			Status:   models.UserStatusActive,
		}
		if err := DB.Create(&admin).Error; err != nil {
			return err
		}
		log.Println("Seeded admin user")
	}

	// 2. 初始化普通用户账号
	var userCount int64
	DB.Model(&models.User{}).Where("username = ?", "user").Count(&userCount)
	if userCount == 0 {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user := models.User{
			Username: "user",
			Password: string(hashedPassword),
			Email:    "user@vhtunnel.com",
			Type:     models.UserTypeUser,
			Status:   models.UserStatusActive,
		}
		if err := DB.Create(&user).Error; err != nil {
			return err
		}
		log.Println("Seeded normal user")
	}

	// 3. 初始化默认服务端节点 (使用当前服务器 IP 101.126.33.173)
	var nodeCount int64
	DB.Model(&models.ServerNode{}).Where("ip = ?", "101.126.33.173").Count(&nodeCount)
	if nodeCount == 0 {
		node := models.ServerNode{
			Name:        "Default-Node-HK",
			IP:          "101.126.33.173",
			BindPort:    7000,
			Status:      models.NodeStatusOnline,
			Region:      "HK",
			Description: "Default Hong Kong Node",
			Token:       "server-token", // 预置 Token
		}
		if err := DB.Create(&node).Error; err != nil {
			return err
		}
		log.Println("Seeded default server node")
	}

	return nil
}
