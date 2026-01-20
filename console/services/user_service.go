package services

import (
	"vhtunnel/console/database"
	"vhtunnel/console/models"
)

type UserService struct{}

func NewUserService() *UserService {
	return &UserService{}
}

// GetUser 获取用户详情
func (s *UserService) GetUser(id uint) (*models.User, error) {
	var user models.User
	if err := database.DB.Preload("ProxyRules").First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// ListUsers 获取用户列表 (分页)
func (s *UserService) ListUsers(page, pageSize int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	database.DB.Model(&models.User{}).Count(&total)

	offset := (page - 1) * pageSize
	if err := database.DB.Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(id uint, updates map[string]interface{}) error {
	return database.DB.Model(&models.User{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id uint) error {
	// 软删除
	return database.DB.Delete(&models.User{}, id).Error
}
