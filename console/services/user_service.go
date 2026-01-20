package services

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"vhtunnel/console/database"
	"vhtunnel/console/models"
)

// UserService 用户服务层
// 负责处理用户相关的业务逻辑
// 职责:
//   - 用户注册和登录
//   - 用户信息的增删改查
//   - 密码加密和验证
type UserService struct {
	db *gorm.DB // 数据库连接
}

// NewUserService 创建用户服务
// 返回:
//   - *UserService: 用户服务实例
func NewUserService() *UserService {
	return &UserService{
		db: database.DB,
	}
}

// LoginRequest 登录请求参数
type LoginRequest struct {
	Username string `json:"username" binding:"required"` // 用户名
	Password string `json:"password" binding:"required"` // 密码
}

// RegisterRequest 注册请求参数
type RegisterRequest struct {
	Username string `json:"username" binding:"required"` // 用户名
	Password string `json:"password" binding:"required"` // 密码
	Email    string `json:"email"`                       // 邮箱
}

// UpdateUserRequest 更新用户请求参数
type UpdateUserRequest struct {
	Email          string `json:"email"`           // 邮箱
	MembershipType string `json:"membership_type"` // 会员类型
	QuotaLimit     int    `json:"quota_limit"`     // 配额限制
	Status         string `json:"status"`          // 状态
}

// Register 用户注册
// 参数:
//   - req: 注册请求参数
//
// 返回:
//   - *models.User: 注册成功的用户信息
//   - error: 注册失败时返回错误
//
// 业务逻辑:
//  1. 检查用户名是否已存在
//  2. 使用 bcrypt 加密密码
//  3. 创建新用户（角色默认为 "user"，会员类型默认为 "free"，配额限制默认为 10）
func (s *UserService) Register(req *RegisterRequest) (*models.User, error) {
	var existingUser models.User
	if err := s.db.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		return nil, errors.New("username already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password failed: %w", err)
	}

	user := &models.User{
		Username:       req.Username,
		Password:       string(hashedPassword),
		Email:          req.Email,
		Role:           "user",
		MembershipType: "free",
		QuotaUsed:      0,
		QuotaLimit:     10,
		Status:         "active",
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, fmt.Errorf("create user failed: %w", err)
	}

	return user, nil
}

// Login 用户登录
// 参数:
//   - req: 登录请求参数
//
// 返回:
//   - *models.User: 登录成功的用户信息
//   - error: 登录失败时返回错误
//
// 业务逻辑:
//  1. 根据用户名查找用户
//  2. 检查用户状态是否正常（active）
//  3. 使用 bcrypt 验证密码
func (s *UserService) Login(req *LoginRequest) (*models.User, error) {
	var user models.User
	if err := s.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		return nil, errors.New("username or password incorrect")
	}

	if user.Status != "active" {
		return nil, errors.New("user is disabled")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("username or password incorrect")
	}

	return &user, nil
}

// GetByID 根据 ID 获取用户
// 参数:
//   - id: 用户 ID
//
// 返回:
//   - *models.User: 用户信息
//   - error: 用户不存在时返回错误
func (s *UserService) GetByID(id uint) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, errors.New("user not found")
	}
	return &user, nil
}

// GetByUsername 根据用户名获取用户
// 参数:
//   - username: 用户名
//
// 返回:
//   - *models.User: 用户信息
//   - error: 用户不存在时返回错误
func (s *UserService) GetByUsername(username string) (*models.User, error) {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}
	return &user, nil
}

// List 获取用户列表（分页）
// 参数:
//   - page: 页码（从 1 开始）
//   - pageSize: 每页数量
//
// 返回:
//   - []*models.User: 用户列表
//   - int64: 总记录数
//   - error: 查询失败时返回错误
func (s *UserService) List(page, pageSize int) ([]*models.User, int64, error) {
	var users []*models.User
	var total int64

	offset := (page - 1) * pageSize

	if err := s.db.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := s.db.Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// Update 更新用户信息
// 参数:
//   - id: 用户 ID
//   - req: 更新请求参数（只更新非空字段）
//
// 返回:
//   - *models.User: 更新后的用户信息
//   - error: 更新失败时返回错误
func (s *UserService) Update(id uint, req *UpdateUserRequest) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, errors.New("user not found")
	}

	if req.Email != "" {
		user.Email = req.Email
	}
	if req.MembershipType != "" {
		user.MembershipType = req.MembershipType
	}
	if req.QuotaLimit != 0 {
		user.QuotaLimit = req.QuotaLimit
	}
	if req.Status != "" {
		user.Status = req.Status
	}

	if err := s.db.Save(&user).Error; err != nil {
		return nil, fmt.Errorf("update user failed: %w", err)
	}

	return &user, nil
}

// Delete 删除用户
// 参数:
//   - id: 用户 ID
//
// 返回:
//   - error: 删除失败时返回错误
func (s *UserService) Delete(id uint) error {
	return s.db.Delete(&models.User{}, id).Error
}
