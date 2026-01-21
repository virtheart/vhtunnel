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
	AdminID    uint
	Route      string
	StatusCode int
	From       *time.Time
	To         *time.Time
}

type UserLogQuery struct {
	UserID     uint
	Route      string
	StatusCode int
	From       *time.Time
	To         *time.Time
}

type AllLogQuery struct {
	Type       string
	UserID     uint
	AdminID    uint
	Route      string
	StatusCode int
	From       *time.Time
	To         *time.Time
}

type UnifiedLog struct {
	ID           uint         `json:"id"`
	LogType      string       `json:"log_type"` // user or admin
	UserID       uint         `json:"user_id,omitempty"`
	AdminID      uint         `json:"admin_id,omitempty"`
	Method       string       `json:"method"`
	Route        string       `json:"route"`
	IP           string       `json:"ip"`
	UserAgent    string       `json:"user_agent"`
	StatusCode   int          `json:"status_code"`
	LatencyMs    int64        `json:"latency_ms"`
	ParamsJSON   string       `json:"params_json"`
	ErrorMessage string       `json:"error_message"`
	CreatedAt    time.Time    `json:"created_at"`
	User         *models.User `json:"user,omitempty"`
	// Admin struct is not defined yet, assume minimal fields or use map
	Admin interface{} `json:"admin,omitempty"`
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

func (s *OperationLogService) ListAllLogs(page int, pageSize int, q AllLogQuery) ([]UnifiedLog, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	// 如果指定了单一类型，直接查询
	if q.Type == "user" {
		records, total, err := s.ListUserLogs(page, pageSize, UserLogQuery{
			UserID:     q.UserID,
			Route:      q.Route,
			StatusCode: q.StatusCode,
			From:       q.From,
			To:         q.To,
		})
		if err != nil {
			return nil, 0, err
		}
		var unified []UnifiedLog
		for _, r := range records {
			unified = append(unified, convertUserLog(r))
		}
		return unified, total, nil
	} else if q.Type == "admin" {
		records, total, err := s.ListAdminLogs(page, pageSize, AdminLogQuery{
			AdminID:    q.AdminID,
			Route:      q.Route,
			StatusCode: q.StatusCode,
			From:       q.From,
			To:         q.To,
		})
		if err != nil {
			return nil, 0, err
		}
		var unified []UnifiedLog
		for _, r := range records {
			unified = append(unified, convertAdminLog(r))
		}
		return unified, total, nil
	}

	// 混合查询: 使用 UNION
	// 注意：这里需要确保 UserOperationLog 和 AdminOperationLog 结构兼容
	// 为了简化，我们只查询共同字段并添加 log_type

	// 构建 SQL
	userQuery := database.DB.Model(&models.UserOperationLog{}).Select("id, 'user' as log_type, user_id, 0 as admin_id, method, route, ip, user_agent, status_code, latency_ms, params_json, '' as error_message, created_at")
	adminQuery := database.DB.Model(&models.AdminOperationLog{}).Select("id, 'admin' as log_type, 0 as user_id, admin_id, method, route, ip, user_agent, status_code, latency_ms, params_json, '' as error_message, created_at")

	// 应用筛选条件
	if q.UserID > 0 {
		userQuery = userQuery.Where("user_id = ?", q.UserID)
		adminQuery = adminQuery.Where("1 = 0")
	}
	if q.AdminID > 0 {
		adminQuery = adminQuery.Where("admin_id = ?", q.AdminID)
		userQuery = userQuery.Where("1 = 0")
	}
	if q.Route != "" {
		userQuery = userQuery.Where("route like ?", "%"+q.Route+"%")
		adminQuery = adminQuery.Where("route like ?", "%"+q.Route+"%")
	}
	if q.StatusCode > 0 {
		userQuery = userQuery.Where("status_code = ?", q.StatusCode)
		adminQuery = adminQuery.Where("status_code = ?", q.StatusCode)
	}
	if q.From != nil {
		userQuery = userQuery.Where("created_at >= ?", *q.From)
		adminQuery = adminQuery.Where("created_at >= ?", *q.From)
	}
	if q.To != nil {
		userQuery = userQuery.Where("created_at <= ?", *q.To)
		adminQuery = adminQuery.Where("created_at <= ?", *q.To)
	}

	// 计算总数
	var userCount, adminCount int64
	if err := userQuery.Count(&userCount).Error; err != nil {
		return nil, 0, err
	}
	if err := adminQuery.Count(&adminCount).Error; err != nil {
		return nil, 0, err
	}
	total := userCount + adminCount

	var records []UnifiedLog
	err := database.DB.Raw("SELECT * FROM ((?) UNION ALL (?)) AS unified_logs ORDER BY created_at DESC LIMIT ? OFFSET ?",
		userQuery, adminQuery, pageSize, (page-1)*pageSize).Scan(&records).Error

	if err != nil {
		return nil, 0, err
	}

	// 填充 User 信息
	var userIDs []uint
	for _, r := range records {
		if r.LogType == "user" && r.UserID > 0 {
			userIDs = append(userIDs, r.UserID)
		}
	}

	if len(userIDs) > 0 {
		var users []models.User
		database.DB.Find(&users, userIDs)
		userMap := make(map[uint]models.User)
		for _, u := range users {
			userMap[u.ID] = u
		}
		for i, r := range records {
			if r.LogType == "user" && r.UserID > 0 {
				if u, ok := userMap[r.UserID]; ok {
					records[i].User = &u
				}
			}
		}
	}

	return records, total, nil
}

func convertUserLog(l models.UserOperationLog) UnifiedLog {
	u := UnifiedLog{
		ID:         l.ID,
		LogType:    "user",
		UserID:     l.UserID,
		Method:     l.Method,
		Route:      l.Route,
		IP:         l.IP,
		UserAgent:  l.UserAgent,
		StatusCode: l.StatusCode,
		LatencyMs:  l.LatencyMs,
		ParamsJSON: l.ParamsJSON,
		CreatedAt:  l.CreatedAt,
	}
	return u
}

func convertAdminLog(l models.AdminOperationLog) UnifiedLog {
	a := UnifiedLog{
		ID:         l.ID,
		LogType:    "admin",
		AdminID:    l.AdminID,
		Method:     l.Method,
		Route:      l.Route,
		IP:         l.IP,
		UserAgent:  l.UserAgent,
		StatusCode: l.StatusCode,
		LatencyMs:  l.LatencyMs,
		ParamsJSON: l.ParamsJSON,
		// ErrorMessage: l.ErrorMessage, // Removed
		CreatedAt: l.CreatedAt,
	}
	// Admin details population skipped
	return a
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
