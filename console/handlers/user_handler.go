package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"vhtunnel/console/middleware"
	"vhtunnel/console/models"
	"vhtunnel/console/services"
)

// UserHandler 用户处理器
// 负责处理所有与用户相关的 HTTP 请求
// 职责:
//   - 参数校验和绑定
//   - 调用 service 层业务逻辑
//   - 构造和返回 HTTP 响应
type UserHandler struct {
	userService *services.UserService
}

// NewUserHandler 创建用户处理器
// 返回:
//   - *UserHandler: 用户处理器实例
func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: services.NewUserService(),
	}
}

// LoginRequest 登录请求参数
// 用于用户登录时验证身份
type LoginRequest struct {
	Username string `json:"username" binding:"required"` // 用户名，必填
	Password string `json:"password" binding:"required"` // 密码，必填
}

// RegisterRequest 注册请求参数
// 用于新用户注册
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32"` // 用户名，3-32字符，必填
	Password string `json:"password" binding:"required,min=6"`        // 密码，最少6字符，必填
	Email    string `json:"email" binding:"omitempty,email"`          // 邮箱，可选，必须符合邮箱格式
}

// UpdateUserRequest 更新用户请求参数
// 用于管理员更新用户信息
type UpdateUserRequest struct {
	Email          string `json:"email" binding:"omitempty,email"`                        // 邮箱，可选
	MembershipType string `json:"membership_type" binding:"omitempty,oneof=free premium"` // 会员类型，可选：free（免费）或 premium（付费）
	QuotaLimit     int    `json:"quota_limit" binding:"omitempty,min=0"`                  // 配额限制，可选，最小为0
	Status         string `json:"status" binding:"omitempty,oneof=active disabled"`       // 状态，可选：active（正常）或 disabled（禁用）
}

// LoginResponse 登录响应
// 返回登录成功后的 Token 和用户信息
type LoginResponse struct {
	Token string       `json:"token"` // JWT Token，用于后续请求的身份认证
	User  *models.User `json:"user"`  // 用户信息（不含密码）
}

// Register 用户注册
//
//	@Summary		用户注册
//	@Description	创建新用户账号，支持免费和付费会员
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		RegisterRequest			true	"注册信息"
//	@Success		201		{object}	map[string]interface{}	"注册成功"
//	@Failure		400		{object}	map[string]interface{}	"请求参数错误或用户名已存在"
//	@Router			/api/v1/auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	svcReq := &services.RegisterRequest{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
	}

	user, err := h.userService.Register(svcReq)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code": 0,
		"msg":  "success",
		"data": user,
	})
}

// Login 用户登录
//
//	@Summary		用户登录
//	@Description	使用用户名和密码登录，成功后返回 JWT Token
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		LoginRequest			true	"登录信息"
//	@Success		200		{object}	map[string]interface{}	"登录成功，返回 Token 和用户信息"
//	@Failure		400		{object}	map[string]interface{}	"请求参数错误"
//	@Failure		401		{object}	map[string]interface{}	"用户名或密码错误，或用户已被禁用"
//	@Failure		500		{object}	map[string]interface{}	"生成 Token 失败"
//	@Router			/api/v1/auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	svcReq := &services.LoginRequest{
		Username: req.Username,
		Password: req.Password,
	}

	user, err := h.userService.Login(svcReq)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	token, err := middleware.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "generate token failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": LoginResponse{
			Token: token,
			User:  user,
		},
	})
}

// GetCurrentUser 获取当前登录用户信息
//
//	@Summary		获取当前用户信息
//	@Description	获取当前登录用户的详细信息（需要 JWT Token）
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			Authorization	header		string					true	"Bearer Token"
//	@Success		200				{object}	map[string]interface{}	"成功返回用户信息"
//	@Failure		401				{object}	map[string]interface{}	"未授权（缺少或无效的 Token）"
//	@Failure		404				{object}	map[string]interface{}	"用户不存在"
//	@Security		BearerAuth
//	@Router			/api/v1/users/me [get]
func (h *UserHandler) GetCurrentUser(c *gin.Context) {
	userID, _ := c.Get("user_id")

	user, err := h.userService.GetByID(userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": user,
	})
}

// GetUserList 获取用户列表（仅管理员）
//
//	@Summary		获取用户列表
//	@Description	分页获取所有用户信息，需要管理员权限
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			page		query		int						false	"页码（默认：1）"
//	@Param			page_size	query		int						false	"每页数量（默认：20）"
//	@Success		200			{object}	map[string]interface{}	"成功返回用户列表和分页信息"
//	@Failure		401			{object}	map[string]interface{}	"未授权"
//	@Failure		403			{object}	map[string]interface{}	"权限不足（非管理员）"
//	@Failure		500			{object}	map[string]interface{}	"服务器错误"
//	@Security		BearerAuth
//	@Router			/api/v1/users [get]
func (h *UserHandler) GetUserList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	users, total, err := h.userService.List(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": gin.H{
			"list":      users,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// GetUser 获取指定用户信息（仅管理员）
//
//	@Summary		获取指定用户信息
//	@Description	根据 ID 获取用户详细信息，需要管理员权限
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int						true	"用户 ID"
//	@Success		200	{object}	map[string]interface{}	"成功返回用户信息"
//	@Failure		400	{object}	map[string]interface{}	"无效的用户 ID"
//	@Failure		401	{object}	map[string]interface{}	"未授权"
//	@Failure		403	{object}	map[string]interface{}	"权限不足（非管理员）"
//	@Failure		404	{object}	map[string]interface{}	"用户不存在"
//	@Security		BearerAuth
//	@Router			/api/v1/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	user, err := h.userService.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": user,
	})
}

// UpdateUser 更新用户信息（仅管理员）
//
//	@Summary		更新用户信息
//	@Description	更新用户的邮箱、会员类型、配额或状态，需要管理员权限
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"用户 ID"
//	@Param			request	body		UpdateUserRequest		true	"更新信息"
//	@Success		200		{object}	map[string]interface{}	"成功返回更新后的用户信息"
//	@Failure		400		{object}	map[string]interface{}	"无效的用户 ID 或请求参数错误"
//	@Failure		401		{object}	map[string]interface{}	"未授权"
//	@Failure		403		{object}	map[string]interface{}	"权限不足（非管理员）"
//	@Security		BearerAuth
//	@Router			/api/v1/users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	svcReq := &services.UpdateUserRequest{
		Email:          req.Email,
		MembershipType: req.MembershipType,
		QuotaLimit:     req.QuotaLimit,
		Status:         req.Status,
	}

	user, err := h.userService.Update(uint(id), svcReq)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": user,
	})
}

// DeleteUser 删除用户（仅管理员）
//
//	@Summary		删除用户
//	@Description	删除指定用户，需要管理员权限
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int						true	"用户 ID"
//	@Success		200	{object}	map[string]interface{}	"删除成功"
//	@Failure		400	{object}	map[string]interface{}	"无效的用户 ID 或删除失败"
//	@Failure		401	{object}	map[string]interface{}	"未授权"
//	@Failure		403	{object}	map[string]interface{}	"权限不足（非管理员）"
//	@Security		BearerAuth
//	@Router			/api/v1/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	if err := h.userService.Delete(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
	})
}
