package services

import (
	"encoding/json"
	"errors"
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"
	"vhtunnel/console/security"

	"gorm.io/gorm"
)

type RealnameService struct{}

func NewRealnameService() *RealnameService {
	return &RealnameService{}
}

type SubmitPersonalRealnameRequest struct {
	PersonalName   string `json:"personal_name" binding:"required"`
	IDCardNo       string `json:"id_card_no" binding:"required"`
	IDCardFrontURL string `json:"id_card_front_url" binding:"required"`
	IDCardBackURL  string `json:"id_card_back_url" binding:"required"`
}

type SubmitCompanyRealnameRequest struct {
	CompanyName        string `json:"company_name" binding:"required"`
	CreditCode         string `json:"credit_code" binding:"required"`
	CompanyAddress     string `json:"company_address"`
	BusinessLicenseURL string `json:"business_license_url" binding:"required"`

	PrincipalName           string `json:"principal_name" binding:"required"`
	PrincipalMobile         string `json:"principal_mobile" binding:"required"`
	PrincipalIDCardNo       string `json:"principal_id_card_no" binding:"required"`
	PrincipalIDCardFrontURL string `json:"principal_id_card_front_url" binding:"required"`
	PrincipalIDCardBackURL  string `json:"principal_id_card_back_url" binding:"required"`
}

type RealnameOpMeta struct {
	OperatorType models.RealnameOperatorType
	OperatorID   *uint
	OperatorName string
	IP           string
	UserAgent    string
	RequestID    string
}

func (s *RealnameService) GetByUserID(userID uint) (*models.UserRealname, error) {
	var r models.UserRealname
	err := database.DB.Where("user_id = ?", userID).First(&r).Error
	if err == nil {
		return &r, nil
	}
	if errors.Is(err, database.ErrNotFound) {
		r = models.UserRealname{
			UserID: userID,
			Type:   models.RealnameTypePersonal,
			Status: models.RealnameStatusUnverified,
		}
		if err := database.DB.Create(&r).Error; err != nil {
			return nil, err
		}
		return &r, nil
	}
	return nil, err
}

func (s *RealnameService) SubmitPersonal(userID uint, req SubmitPersonalRealnameRequest, meta RealnameOpMeta) (*models.UserRealname, error) {
	now := time.Now()
	return s.withRealnameTx(userID, func(tx *gorm.DB, r *models.UserRealname) error {
		idCardEnc, err := security.EncryptString(req.IDCardNo)
		if err != nil {
			return err
		}

		r.Type = models.RealnameTypePersonal
		r.Status = models.RealnameStatusPending
		r.PersonalName = req.PersonalName
		r.PersonalIDCardNoEnc = idCardEnc
		r.PersonalIDCardNoHash = security.HashString(req.IDCardNo)
		r.PersonalIDCardNoMasked = security.MaskIDCard(req.IDCardNo)
		r.IDCardFrontURL = req.IDCardFrontURL
		r.IDCardBackURL = req.IDCardBackURL
		r.RejectReason = ""
		r.SubmittedAt = &now
		r.VerifiedAt = nil
		r.VerifiedByAdminID = nil

		if err := tx.Save(r).Error; err != nil {
			return err
		}

		snapshot, _ := json.Marshal(map[string]interface{}{
			"type":                r.Type,
			"status":              r.Status,
			"personal_name":       r.PersonalName,
			"personal_id_card_no": r.PersonalIDCardNoMasked,
			"id_card_front_url":   r.IDCardFrontURL,
			"id_card_back_url":    r.IDCardBackURL,
		})
		return s.insertOpTx(tx, r, "submit_personal", meta, string(snapshot))
	})
}

func (s *RealnameService) SubmitCompany(userID uint, req SubmitCompanyRealnameRequest, meta RealnameOpMeta) (*models.UserRealname, error) {
	now := time.Now()
	return s.withRealnameTx(userID, func(tx *gorm.DB, r *models.UserRealname) error {
		principalIDEnc, err := security.EncryptString(req.PrincipalIDCardNo)
		if err != nil {
			return err
		}

		r.Type = models.RealnameTypeCompany
		r.Status = models.RealnameStatusPending

		r.CompanyName = req.CompanyName
		r.CreditCode = req.CreditCode
		r.CompanyAddress = req.CompanyAddress
		r.BusinessLicenseURL = req.BusinessLicenseURL

		r.PrincipalName = req.PrincipalName
		r.PrincipalMobile = req.PrincipalMobile
		r.PrincipalIDCardNoEnc = principalIDEnc
		r.PrincipalIDCardNoHash = security.HashString(req.PrincipalIDCardNo)
		r.PrincipalIDCardNoMasked = security.MaskIDCard(req.PrincipalIDCardNo)
		r.PrincipalIDCardFrontURL = req.PrincipalIDCardFrontURL
		r.PrincipalIDCardBackURL = req.PrincipalIDCardBackURL

		r.RejectReason = ""
		r.SubmittedAt = &now
		r.VerifiedAt = nil
		r.VerifiedByAdminID = nil

		if err := tx.Save(r).Error; err != nil {
			return err
		}

		snapshot, _ := json.Marshal(map[string]interface{}{
			"type":                        r.Type,
			"status":                      r.Status,
			"company_name":                r.CompanyName,
			"credit_code":                 r.CreditCode,
			"company_address":             r.CompanyAddress,
			"business_license_url":        r.BusinessLicenseURL,
			"principal_name":              r.PrincipalName,
			"principal_mobile":            r.PrincipalMobile,
			"principal_id_card_no":        r.PrincipalIDCardNoMasked,
			"principal_id_card_front_url": r.PrincipalIDCardFrontURL,
			"principal_id_card_back_url":  r.PrincipalIDCardBackURL,
		})
		return s.insertOpTx(tx, r, "submit_company", meta, string(snapshot))
	})
}

func (s *RealnameService) AdminApprove(realnameID uint, adminID uint, adminName string, meta RealnameOpMeta) (*models.UserRealname, error) {
	now := time.Now()
	var updated models.UserRealname
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var r models.UserRealname
		if err := tx.Where("id = ?", realnameID).First(&r).Error; err != nil {
			return err
		}

		r.Status = models.RealnameStatusVerified
		r.RejectReason = ""
		r.VerifiedAt = &now
		r.VerifiedByAdminID = &adminID
		if err := tx.Save(&r).Error; err != nil {
			return err
		}

		meta.OperatorType = models.RealnameOperatorTypeAdmin
		meta.OperatorID = &adminID
		meta.OperatorName = adminName

		snapshot, _ := json.Marshal(map[string]interface{}{
			"type":        r.Type,
			"status":      r.Status,
			"realname_id": r.ID,
		})
		if err := s.insertOpTx(tx, &r, "approve", meta, string(snapshot)); err != nil {
			return err
		}

		updated = r
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *RealnameService) AdminReject(realnameID uint, adminID uint, adminName string, reason string, meta RealnameOpMeta) (*models.UserRealname, error) {
	now := time.Now()
	var updated models.UserRealname
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var r models.UserRealname
		if err := tx.Where("id = ?", realnameID).First(&r).Error; err != nil {
			return err
		}

		r.Status = models.RealnameStatusRejected
		r.RejectReason = reason
		r.VerifiedAt = &now
		r.VerifiedByAdminID = &adminID
		if err := tx.Save(&r).Error; err != nil {
			return err
		}

		meta.OperatorType = models.RealnameOperatorTypeAdmin
		meta.OperatorID = &adminID
		meta.OperatorName = adminName

		snapshot, _ := json.Marshal(map[string]interface{}{
			"type":          r.Type,
			"status":        r.Status,
			"realname_id":   r.ID,
			"reject_reason": reason,
		})
		if err := s.insertOpTx(tx, &r, "reject", meta, string(snapshot)); err != nil {
			return err
		}

		updated = r
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *RealnameService) ListRealnames(page int, pageSize int, status string) ([]models.UserRealname, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	var records []models.UserRealname
	query := database.DB.Model(&models.UserRealname{}).Preload("User")
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (s *RealnameService) ListOps(realnameID uint, page int, pageSize int) ([]models.UserRealnameOp, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	var records []models.UserRealnameOp
	query := database.DB.Model(&models.UserRealnameOp{}).Where("realname_id = ?", realnameID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (s *RealnameService) withRealnameTx(userID uint, fn func(tx *gorm.DB, r *models.UserRealname) error) (*models.UserRealname, error) {
	var updated models.UserRealname
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var r models.UserRealname
		err := tx.Where("user_id = ?", userID).First(&r).Error
		if err != nil {
			if errors.Is(err, database.ErrNotFound) {
				r = models.UserRealname{
					UserID: userID,
					Type:   models.RealnameTypePersonal,
					Status: models.RealnameStatusUnverified,
				}
				if err := tx.Create(&r).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}

		if err := fn(tx, &r); err != nil {
			return err
		}
		updated = r
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *RealnameService) insertOpTx(tx *gorm.DB, r *models.UserRealname, op string, meta RealnameOpMeta, snapshotJSON string) error {
	record := models.UserRealnameOp{
		UserID:       r.UserID,
		RealnameID:   r.ID,
		Operation:    op,
		OperatorType: meta.OperatorType,
		OperatorID:   meta.OperatorID,
		OperatorName: meta.OperatorName,
		IP:           meta.IP,
		UserAgent:    meta.UserAgent,
		RequestID:    meta.RequestID,
		SnapshotJSON: snapshotJSON,
	}
	return tx.Create(&record).Error
}
