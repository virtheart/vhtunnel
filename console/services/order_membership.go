package services

import (
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *OrderService) ApplyMembershipForPaidOrder(orderID uint) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		var order models.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Plan").Where("id = ?", orderID).First(&order).Error; err != nil {
			return err
		}
		if order.Status != models.OrderStatusPaid {
			return gorm.ErrInvalidData
		}

		if order.MembershipStartAt != nil && order.MembershipEndAt != nil && order.DurationDaysSnapshot > 0 {
			return nil
		}

		paidAt := time.Now()
		if order.PaidAt != nil {
			paidAt = *order.PaidAt
		}

		durationDays := order.DurationDaysSnapshot
		if durationDays <= 0 {
			durationDays = order.Plan.DurationDays
		}
		if durationDays <= 0 {
			durationDays = 30
		}

		var membership models.UserMembership
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", order.UserID).First(&membership).Error
		if err != nil {
			if err != database.ErrNotFound {
				return err
			}
			membership = models.UserMembership{UserID: order.UserID, PlanID: order.PlanID}
			if err := tx.Create(&membership).Error; err != nil {
				return err
			}
		}

		start := paidAt
		if membership.ExpireAt != nil && membership.ExpireAt.After(start) {
			start = *membership.ExpireAt
		}
		end := start.Add(time.Duration(durationDays) * 24 * time.Hour)

		if err := tx.Model(&models.Order{}).Where("id = ?", order.ID).Updates(map[string]interface{}{
			"membership_start_at":    &start,
			"membership_end_at":      &end,
			"duration_days_snapshot": durationDays,
		}).Error; err != nil {
			return err
		}

		return tx.Model(&models.UserMembership{}).Where("id = ?", membership.ID).Updates(map[string]interface{}{
			"plan_id":   order.PlanID,
			"expire_at": &end,
		}).Error
	})
}
