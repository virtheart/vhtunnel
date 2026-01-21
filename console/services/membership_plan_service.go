package services

import (
	"vhtunnel/console/database"
	"vhtunnel/console/models"
)

type MembershipPlanService struct{}

func NewMembershipPlanService() *MembershipPlanService {
	return &MembershipPlanService{}
}

func (s *MembershipPlanService) ListPlans() ([]models.MembershipPlan, error) {
	var plans []models.MembershipPlan
	if err := database.DB.Where("deleted_at IS NULL").Order("price asc").Find(&plans).Error; err != nil {
		return nil, err
	}
	return plans, nil
}

func (s *MembershipPlanService) GetPlan(id uint) (*models.MembershipPlan, error) {
	var plan models.MembershipPlan
	if err := database.DB.First(&plan, id).Error; err != nil {
		return nil, err
	}
	return &plan, nil
}

func (s *MembershipPlanService) CreatePlan(plan *models.MembershipPlan) error {
	return database.DB.Create(plan).Error
}

func (s *MembershipPlanService) UpdatePlan(id uint, updates map[string]interface{}) error {
	return database.DB.Model(&models.MembershipPlan{}).Where("id = ?", id).Updates(updates).Error
}

func (s *MembershipPlanService) DeletePlan(id uint) error {
	return database.DB.Delete(&models.MembershipPlan{}, id).Error
}
