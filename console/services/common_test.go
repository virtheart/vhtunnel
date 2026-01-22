package services

import (
	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// setupTestDB initializes an in-memory SQLite database for testing
func setupTestDB() {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		panic("failed to connect to in-memory database")
	}

	// Auto migrate all models used in tests
	err = db.AutoMigrate(
		&models.Order{},
		&models.RefundRequest{},
		&models.MembershipPlan{},
		&models.User{},
		&models.NodeMetricsHistory{},
		&models.TrafficHourly{},
		&models.Tunnel{},
		&models.UserMembership{},
		&models.UserRealname{},
	)
	if err != nil {
		panic("failed to migrate database")
	}

	database.DB = db
}
