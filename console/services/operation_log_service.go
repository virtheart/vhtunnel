package services

import (
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"
)

type OperationLogService struct{}

func NewOperationLogService() *OperationLogService {
	return &OperationLogService{}
}

type AdminLogQuery struct {
	AdminID     uint
	Route       string
	StatusCode  int
	From        *time.Time
	To          *time.Time
}

type UserLogQuery struct {
	UserID     uint
	Route      string
	StatusCode int
	From       *time.Time
	To         *time.Time
}

func (s *OperationLogService) ListAdminLogs(page int, pageSize int, q AdminLogQuery) ([]models.AdminOperationLog, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	query := database.DB.Model(&models.AdminOperationLog{})
	if q.AdminID > 0 {
		query = query.Where("admin_id = ?", q.AdminID)
	}
	if q.Route != "" {
		query = query.Where("route like ?", "%"+q.Route+"%")
	}
	if q.StatusCode > 0 {
		query = query.Where("status_code = ?", q.StatusCode)
	}
	if q.From != nil {
		query = query.Where("created_at >= ?", *q.From)
	}
	if q.To != nil {
		query = query.Where("created_at <= ?", *q.To)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var records []models.AdminOperationLog
	if err := query.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (s *OperationLogService) ListUserLogs(page int, pageSize int, q UserLogQuery) ([]models.UserOperationLog, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	query := database.DB.Model(&models.UserOperationLog{})
	if q.UserID > 0 {
		query = query.Where("user_id = ?", q.UserID)
	}
	if q.Route != "" {
		query = query.Where("route like ?", "%"+q.Route+"%")
	}
	if q.StatusCode > 0 {
		query = query.Where("status_code = ?", q.StatusCode)
	}
	if q.From != nil {
		query = query.Where("created_at >= ?", *q.From)
	}
	if q.To != nil {
		query = query.Where("created_at <= ?", *q.To)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var records []models.UserOperationLog
	if err := query.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

