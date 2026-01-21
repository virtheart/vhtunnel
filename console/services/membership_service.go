package services

import (
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"
)

type MembershipService struct{}

func NewMembershipService() *MembershipService {
	return &MembershipService{}
}

func (s *MembershipService) SetMembership(userID uint, planID uint, expireAt *time.Time) error {
	var membership models.UserMembership
	err := database.DB.Where("user_id = ?", userID).First(&membership).Error
	if err == nil {
		return database.DB.Model(&membership).Updates(map[string]interface{}{
			"plan_id":   planID,
			"expire_at": expireAt,
		}).Error
	}
	if err != nil && err != database.ErrNotFound {
		return err
	}
	newMembership := models.UserMembership{UserID: userID, PlanID: planID, ExpireAt: expireAt}
	return database.DB.Create(&newMembership).Error
}

func (s *MembershipService) GetDefaultPlan() (*models.MembershipPlan, error) {
	var plan models.MembershipPlan
	if err := database.DB.Where("is_default = ?", true).First(&plan).Error; err != nil {
		return nil, err
	}
	return &plan, nil
}

func (s *MembershipService) GetEffectivePlanByUserID(userID uint) (*models.MembershipPlan, *time.Time, error) {
	var membership models.UserMembership
	err := database.DB.Preload("Plan").Where("user_id = ?", userID).First(&membership).Error
	if err != nil {
		if err == database.ErrNotFound {
			defaultPlan, err := s.GetDefaultPlan()
			if err != nil {
				return nil, nil, err
			}
			newMembership := models.UserMembership{UserID: userID, PlanID: defaultPlan.ID}
			if err := database.DB.Create(&newMembership).Error; err != nil {
				return nil, nil, err
			}
			return defaultPlan, nil, nil
		}
		return nil, nil, err
	}

	if membership.ExpireAt != nil && membership.ExpireAt.Before(time.Now()) {
		defaultPlan, err := s.GetDefaultPlan()
		if err != nil {
			return nil, nil, err
		}
		return defaultPlan, nil, nil
	}

	return &membership.Plan, membership.ExpireAt, nil
}
