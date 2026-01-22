package services

import (
	"errors"
	"fmt"
	"time"

	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"gorm.io/gorm"
)

const AccountDeletionConfirmPhrase = "我同意注销账号申请"

type SubmitAccountDeletionRequest struct {
	AgreeDeleteTunnels bool   `json:"agree_delete_tunnels"`
	AgreeDeleteTraffic bool   `json:"agree_delete_traffic"`
	AgreeDeleteOther   bool   `json:"agree_delete_other"`
	Reason             string `json:"reason" binding:"required"`
	ConfirmText        string `json:"confirm_text" binding:"required"`
}

type AccountDeletionAdminDecisionRequest struct {
	Note string `json:"note"`
}

type AccountDeletionAdminRejectRequest struct {
	Reason string `json:"reason" binding:"required"`
}

type AccountDeletionService struct{}

func NewAccountDeletionService() *AccountDeletionService {
	return &AccountDeletionService{}
}

func (s *AccountDeletionService) GetLatestByUserID(userID uint) (*models.AccountDeletionRequest, error) {
	var record models.AccountDeletionRequest
	err := database.DB.Where("user_id = ?", userID).Order("id desc").First(&record).Error
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (s *AccountDeletionService) Submit(userID uint, req SubmitAccountDeletionRequest) (*models.AccountDeletionRequest, error) {
	if req.ConfirmText != AccountDeletionConfirmPhrase {
		return nil, fmt.Errorf("确认内容不正确，请输入：%s", AccountDeletionConfirmPhrase)
	}
	if !req.AgreeDeleteTunnels || !req.AgreeDeleteTraffic || !req.AgreeDeleteOther {
		return nil, fmt.Errorf("请勾选同意删除相关数据")
	}

	var cnt int64
	if err := database.DB.Model(&models.AccountDeletionRequest{}).
		Where("user_id = ? AND status IN ?", userID, []models.AccountDeletionStatus{
			models.AccountDeletionStatusPending,
			models.AccountDeletionStatusApproved,
		}).
		Count(&cnt).Error; err != nil {
		return nil, err
	}
	if cnt > 0 {
		return nil, fmt.Errorf("已存在进行中的注销申请")
	}

	record := models.AccountDeletionRequest{
		UserID:             userID,
		Status:             models.AccountDeletionStatusPending,
		AgreeDeleteTunnels: req.AgreeDeleteTunnels,
		AgreeDeleteTraffic: req.AgreeDeleteTraffic,
		AgreeDeleteOther:   req.AgreeDeleteOther,
		Reason:             req.Reason,
		ConfirmText:        req.ConfirmText,
	}
	if err := database.DB.Create(&record).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

func (s *AccountDeletionService) RevokeByUser(userID uint) (*models.AccountDeletionRequest, error) {
	var record models.AccountDeletionRequest
	err := database.DB.Where("user_id = ? AND status IN ?", userID, []models.AccountDeletionStatus{
		models.AccountDeletionStatusPending,
		models.AccountDeletionStatusApproved,
	}).Order("id desc").First(&record).Error
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, fmt.Errorf("没有可撤回的注销申请")
		}
		return nil, err
	}

	now := time.Now()
	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{
			"status":     models.AccountDeletionStatusRevoked,
			"revoked_at": &now,
			"updated_at": now,
		}
		if err := tx.Model(&models.AccountDeletionRequest{}).Where("id = ?", record.ID).Updates(updates).Error; err != nil {
			return err
		}
		if record.Status == models.AccountDeletionStatusApproved {
			if err := tx.Model(&models.User{}).Where("id = ? AND status = ?", userID, models.UserStatusDeleting).
				Update("status", models.UserStatusActive).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	record.Status = models.AccountDeletionStatusRevoked
	record.RevokedAt = &now
	record.UpdatedAt = now
	return &record, nil
}

func (s *AccountDeletionService) AdminList(page, pageSize int, status string) ([]models.AccountDeletionRequest, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 200 {
		pageSize = 200
	}

	query := database.DB.Model(&models.AccountDeletionRequest{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var records []models.AccountDeletionRequest
	if err := query.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (s *AccountDeletionService) AdminApprove(id uint, adminID uint, adminName string, note string) (*models.AccountDeletionRequest, error) {
	var record models.AccountDeletionRequest
	if err := database.DB.First(&record, id).Error; err != nil {
		return nil, err
	}
	if record.Status != models.AccountDeletionStatusPending {
		return nil, fmt.Errorf("当前状态不允许通过审核")
	}

	now := time.Now()
	purgeAt := now.Add(7 * 24 * time.Hour)
	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{
			"status":      models.AccountDeletionStatusApproved,
			"admin_id":    &adminID,
			"admin_name":  adminName,
			"admin_note":  note,
			"reviewed_at": &now,
			"approved_at": &now,
			"purge_at":    &purgeAt,
			"updated_at":  now,
		}
		if err := tx.Model(&models.AccountDeletionRequest{}).Where("id = ?", record.ID).Updates(updates).Error; err != nil {
			return err
		}
		res := tx.Model(&models.User{}).Where("id = ? AND status = ?", record.UserID, models.UserStatusActive).
			Update("status", models.UserStatusDeleting)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return fmt.Errorf("用户状态不允许进入注销中")
		}
		return nil
	}); err != nil {
		return nil, err
	}
	record.Status = models.AccountDeletionStatusApproved
	record.AdminID = &adminID
	record.AdminName = adminName
	record.AdminNote = note
	record.ReviewedAt = &now
	record.ApprovedAt = &now
	record.PurgeAt = &purgeAt
	record.UpdatedAt = now
	return &record, nil
}

func (s *AccountDeletionService) AdminReject(id uint, adminID uint, adminName string, reason string) (*models.AccountDeletionRequest, error) {
	var record models.AccountDeletionRequest
	if err := database.DB.First(&record, id).Error; err != nil {
		return nil, err
	}
	if record.Status != models.AccountDeletionStatusPending {
		return nil, fmt.Errorf("当前状态不允许驳回")
	}

	now := time.Now()
	updates := map[string]any{
		"status":      models.AccountDeletionStatusRejected,
		"admin_id":    &adminID,
		"admin_name":  adminName,
		"admin_note":  reason,
		"reviewed_at": &now,
		"rejected_at": &now,
		"updated_at":  now,
	}
	if err := database.DB.Model(&models.AccountDeletionRequest{}).Where("id = ?", record.ID).Updates(updates).Error; err != nil {
		return nil, err
	}
	record.Status = models.AccountDeletionStatusRejected
	record.AdminID = &adminID
	record.AdminName = adminName
	record.AdminNote = reason
	record.ReviewedAt = &now
	record.RejectedAt = &now
	record.UpdatedAt = now
	return &record, nil
}
