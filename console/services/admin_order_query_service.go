package services

import (
	"vhtunnel/console/database"
	"vhtunnel/console/models"
)

type AdminOrderQueryService struct{}

func NewAdminOrderQueryService() *AdminOrderQueryService {
	return &AdminOrderQueryService{}
}

func (s *AdminOrderQueryService) List(page int, pageSize int) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64
	db := database.DB.Model(&models.Order{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	if err := db.Preload("User").Preload("Plan").Order("id desc").Offset(offset).Limit(pageSize).Find(&orders).Error; err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}
