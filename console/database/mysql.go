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
		&models.UserRealname{},
		&models.UserRealnameOp{},
		&models.AccountDeletionRequest{},
		&models.AdminOperationLog{},
		&models.UserOperationLog{},
		&models.ServerNode{},
		&models.Tunnel{},
		&models.MembershipPlan{},
		&models.UserMembership{},
		&models.RefundRequest{},
		&models.Order{},
		&models.PaymentConfig{},
		&models.TrafficHourly{},
		&models.NodeMetricsHistory{},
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
	var defaultPlan models.MembershipPlan
	if err := ensureMembershipPlans(&defaultPlan); err != nil {
		return err
	}

	if err := ensureNodeDefaults(); err != nil {
		return err
	}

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

	if err := ensureUserMemberships(defaultPlan.ID); err != nil {
		return err
	}

	if err := ensureUserRealnames(); err != nil {
		return err
	}

	if err := ensurePaymentConfigs(); err != nil {
		return err
	}

	return nil
}

func ensurePaymentConfigs() error {
	configs := []struct {
		Provider   string
		ConfigJSON string
	}{
		{
			Provider: "alipay",
			ConfigJSON: `{
  "app_id": "",
  "private_key": "",
  "alipay_public_key": "",
  "notify_url": "http://YOUR_DOMAIN/api/v1/payments/alipay/notify",
  "return_url": "",
  "gateway": "https://openapi-sandbox.dl.alipaydev.com/gateway.do"
}`,
		},
		{
			Provider: "wechat",
			ConfigJSON: `{
  "app_id": "",
  "mch_id": "",
  "api_key": ""
}`,
		},
	}

	for _, c := range configs {
		var count int64
		DB.Model(&models.PaymentConfig{}).Where("provider = ?", c.Provider).Count(&count)
		if count == 0 {
			cfg := models.PaymentConfig{
				Provider:   c.Provider,
				ConfigJSON: c.ConfigJSON,
				IsEnabled:  false,
			}
			if err := DB.Create(&cfg).Error; err != nil {
				return err
			}
			log.Printf("Seeded default %s config", c.Provider)
		}
	}
	return nil
}

func ensureNodeDefaults() error {
	updates := map[string]interface{}{
		"cpu_limit":                  2,
		"memory_limit":               2,
		"bandwidth_limit":            5,
		"max_tunnels":                500,
		"is_free_node":               true,
		"max_concurrency_per_tunnel": 0,
	}
	return DB.Model(&models.ServerNode{}).Where("cpu_limit = 0 OR memory_limit = 0 OR bandwidth_limit = 0 OR max_tunnels = 0").Updates(updates).Error
}

func ensureMembershipPlans(defaultPlan *models.MembershipPlan) error {
	plans := []models.MembershipPlan{
		{Name: "Free", Price: 0, DurationDays: 0, MaxTunnels: 3, MaxTotalConcurrency: 15, MaxTunnelConcurrency: 5, IsDefault: true},
		{Name: "VIP", Price: 9900, DurationDays: 30, MaxTunnels: 30, MaxTotalConcurrency: 1500, MaxTunnelConcurrency: 1500, IsDefault: false},
		{Name: "Platinum", Price: 19900, DurationDays: 30, MaxTunnels: 60, MaxTotalConcurrency: 6000, MaxTunnelConcurrency: 6000, IsDefault: false},
	}

	for _, p := range plans {
		var existing models.MembershipPlan
		err := DB.Where("name = ?", p.Name).First(&existing).Error
		if err == nil {
			_ = DB.Model(&existing).Updates(map[string]interface{}{
				"price":                  p.Price,
				"duration_days":          p.DurationDays,
				"max_tunnels":            p.MaxTunnels,
				"max_total_concurrency":  p.MaxTotalConcurrency,
				"max_tunnel_concurrency": p.MaxTunnelConcurrency,
				"is_default":             p.IsDefault,
			}).Error
			continue
		}
		if err != nil && err != ErrNotFound {
			return err
		}
		if err := DB.Create(&p).Error; err != nil {
			return err
		}
	}

	if err := DB.Where("is_default = ?", true).First(defaultPlan).Error; err != nil {
		if err == ErrNotFound {
			return fmt.Errorf("default membership plan not found")
		}
		return err
	}
	return nil
}

func ensureUserMemberships(defaultPlanID uint) error {
	var users []models.User
	if err := DB.Find(&users).Error; err != nil {
		return err
	}
	for _, u := range users {
		var count int64
		DB.Model(&models.UserMembership{}).Where("user_id = ?", u.ID).Count(&count)
		if count > 0 {
			continue
		}
		m := models.UserMembership{UserID: u.ID, PlanID: defaultPlanID}
		if err := DB.Create(&m).Error; err != nil {
			return err
		}
	}
	return nil
}

func ensureUserRealnames() error {
	var users []models.User
	if err := DB.Select("id").Find(&users).Error; err != nil {
		return err
	}
	for _, u := range users {
		var count int64
		DB.Model(&models.UserRealname{}).Where("user_id = ?", u.ID).Count(&count)
		if count > 0 {
			continue
		}
		r := models.UserRealname{
			UserID: u.ID,
			Type:   models.RealnameTypePersonal,
			Status: models.RealnameStatusUnverified,
		}
		if err := DB.Create(&r).Error; err != nil {
			return err
		}
	}
	return nil
}
