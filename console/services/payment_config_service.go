package services

import (
	"vhtunnel/console/database"
	"vhtunnel/console/models"
)

type PaymentConfigService struct{}

func NewPaymentConfigService() *PaymentConfigService {
	return &PaymentConfigService{}
}

func (s *PaymentConfigService) GetEnabled(provider string) (*models.PaymentConfig, error) {
	var cfg models.PaymentConfig
	if err := database.DB.Where("provider = ? AND is_enabled = ?", provider, true).First(&cfg).Error; err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (s *PaymentConfigService) ListAll() ([]models.PaymentConfig, error) {
	var items []models.PaymentConfig
	if err := database.DB.Order("id desc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *PaymentConfigService) Upsert(provider string, configJSON string, enabled bool) error {
	var existing models.PaymentConfig
	err := database.DB.Where("provider = ?", provider).First(&existing).Error
	if err == nil {
		return database.DB.Model(&existing).Updates(map[string]interface{}{
			"config_json": configJSON,
			"is_enabled":  enabled,
		}).Error
	}
	if err != nil && err != database.ErrNotFound {
		return err
	}
	return database.DB.Create(&models.PaymentConfig{Provider: provider, ConfigJSON: configJSON, IsEnabled: enabled}).Error
}
