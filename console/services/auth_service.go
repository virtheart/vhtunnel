package services

import (
	"errors"
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/middleware"
	"vhtunnel/console/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

// Register 注册用户
func (s *AuthService) Register(username, password, email, ip string) (*models.User, error) {
	// 检查用户名是否存在
	var count int64
	database.DB.Model(&models.User{}).Where("username = ?", username).Count(&count)
	if count > 0 {
		return nil, errors.New("username already exists")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Username:   username,
		Password:   string(hashedPassword),
		Email:      email,
		Type:       models.UserTypeUser,
		Status:     models.UserStatusActive,
		RegisterIP: ip,
	}

	if err := database.DB.Create(user).Error; err != nil {
		return nil, err
	}

	membershipService := NewMembershipService()
	defaultPlan, err := membershipService.GetDefaultPlan()
	if err != nil {
		return nil, err
	}
	membership := models.UserMembership{UserID: user.ID, PlanID: defaultPlan.ID}
	if err := database.DB.Create(&membership).Error; err != nil {
		return nil, err
	}

	realname := models.UserRealname{
		UserID: user.ID,
		Type:   models.RealnameTypePersonal,
		Status: models.RealnameStatusUnverified,
	}
	if err := database.DB.Create(&realname).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// Login 用户登录
func (s *AuthService) Login(username, password, ip string) (string, string, *models.User, error) {
	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", nil, errors.New("invalid credentials")
		}
		return "", "", nil, err
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", nil, errors.New("invalid credentials")
	}

	if user.Status != models.UserStatusActive {
		if user.Status == models.UserStatusDeleting {
			return "", "", nil, errors.New("account is deleting")
		}
		return "", "", nil, errors.New("account is disabled")
	}

	// 更新登录信息
	now := time.Now()
	user.LastLoginAt = &now
	user.LastLoginIP = ip
	database.DB.Model(&user).Updates(map[string]interface{}{
		"last_login_at": user.LastLoginAt,
		"last_login_ip": user.LastLoginIP,
	})

	// 生成 Token
	accessToken, refreshToken, err := middleware.GenerateToken(user.ID, user.Username, string(user.Type))
	if err != nil {
		return "", "", nil, err
	}

	return accessToken, refreshToken, &user, nil
}

// RefreshToken 刷新 Token
func (s *AuthService) RefreshToken(refreshToken string) (string, string, error) {
	// 解析 Refresh Token
	claims, err := middleware.ParseToken(refreshToken)
	if err != nil {
		return "", "", err
	}

	// 验证 Token 类型
	if claims.Subject != "refresh" {
		return "", "", errors.New("invalid token type")
	}

	var user models.User
	if err := database.DB.Select("id", "status").First(&user, claims.UserID).Error; err != nil {
		return "", "", err
	}
	if user.Status != models.UserStatusActive {
		return "", "", errors.New("account is disabled")
	}

	// 生成新 Token
	newAccessToken, newRefreshToken, err := middleware.GenerateToken(claims.UserID, claims.Username, claims.Role)
	if err != nil {
		return "", "", err
	}

	return newAccessToken, newRefreshToken, nil
}
