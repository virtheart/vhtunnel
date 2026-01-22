package services

import (
	"log"
	"time"

	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AccountDeletionMonitor struct{}

func NewAccountDeletionMonitor() *AccountDeletionMonitor {
	return &AccountDeletionMonitor{}
}

func (m *AccountDeletionMonitor) Start() {
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			m.runOnce()
		}
	}()
}

func (m *AccountDeletionMonitor) runOnce() {
	now := time.Now()

	var reqs []models.AccountDeletionRequest
	if err := database.DB.
		Where("status = ? AND purge_at IS NOT NULL AND purge_at <= ?", models.AccountDeletionStatusApproved, now).
		Order("id asc").
		Limit(200).
		Find(&reqs).Error; err != nil {
		log.Printf("account deletion monitor: list failed: %v", err)
		return
	}

	for _, req := range reqs {
		if err := m.purgeByRequestID(req.ID); err != nil {
			log.Printf("account deletion monitor: purge request_id=%d user_id=%d failed: %v", req.ID, req.UserID, err)
		}
	}
}

func (m *AccountDeletionMonitor) purgeByRequestID(requestID uint) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		var req models.AccountDeletionRequest
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&req, requestID).Error; err != nil {
			return err
		}
		if req.Status != models.AccountDeletionStatusApproved || req.PurgeAt == nil || time.Now().Before(*req.PurgeAt) {
			return nil
		}

		userID := req.UserID

		var tunnelIDs []uint
		if err := tx.Model(&models.Tunnel{}).Where("user_id = ?", userID).Pluck("id", &tunnelIDs).Error; err != nil {
			return err
		}
		if len(tunnelIDs) > 0 {
			if err := tx.Where("tunnel_id IN ?", tunnelIDs).Delete(&models.TrafficHourly{}).Error; err != nil {
				return err
			}
		}

		if err := tx.Exec("DELETE FROM vh_user_operation_logs WHERE user_id = ?", userID).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM vh_user_realname_ops WHERE user_id = ?", userID).Error; err != nil {
			return err
		}

		if err := tx.Unscoped().Where("user_id = ?", userID).Delete(&models.UserRealname{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("user_id = ?", userID).Delete(&models.UserMembership{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("user_id = ?", userID).Delete(&models.Order{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("user_id = ?", userID).Delete(&models.Tunnel{}).Error; err != nil {
			return err
		}

		if err := tx.Where("user_id = ?", userID).Delete(&models.AccountDeletionRequest{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("id = ?", userID).Delete(&models.User{}).Error; err != nil {
			return err
		}
		return nil
	})
}
