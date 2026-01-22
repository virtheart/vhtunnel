package handlers

import (
	"net/http"
	"vhtunnel/console/database"
	"vhtunnel/console/middleware"
	"vhtunnel/console/models"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService       *services.AuthService
	nodeService       *services.NodeService
	membershipService *services.MembershipService
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		authService:       services.NewAuthService(),
		nodeService:       services.NewNodeService(),
		membershipService: services.NewMembershipService(),
	}
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Password string `json:"password" binding:"required,min=6"`
	Email    string `json:"email" binding:"email"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	Username     string `json:"username"`
	Role         string `json:"role"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// Register 用户注册
// @Summary 用户注册
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "注册信息"
// @Success 200 {object} response.Response{data=models.User}
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	user, err := h.authService.Register(req.Username, req.Password, req.Email, c.ClientIP())
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	response.Success(c, user)
}

// Login 用户登录
// @Summary 用户登录
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "登录信息"
// @Success 200 {object} response.Response{data=LoginResponse}
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	accessToken, refreshToken, user, err := h.authService.Login(req.Username, req.Password, c.ClientIP())
	if err != nil {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, err.Error())
		return
	}

	response.Success(c, LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Username:     user.Username,
		Role:         string(user.Type),
	})
}

// RefreshToken 刷新 Token
// @Summary 刷新 Token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RefreshTokenRequest true "刷新 Token 请求"
// @Success 200 {object} response.Response{data=LoginResponse}
// @Router /auth/refresh-token [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	accessToken, refreshToken, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, err.Error())
		return
	}

	response.Success(c, LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

// VerifyUser 验证用户 (供Server Node调用)
// @Summary 验证用户
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body map[string]string true "验证信息 {token}"
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Router /auth/verify [post]
func (h *AuthHandler) VerifyUser(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	secret := c.GetHeader("X-Node-Secret")
	if secret == "" {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "X-Node-Secret header required")
		return
	}
	if _, err := h.nodeService.GetNodeBySecret(secret); err != nil {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "invalid node secret")
		return
	}

	// 1. 验证 JWT
	claims, err := middleware.ParseToken(req.Token)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "invalid token: "+err.Error())
		return
	}

	var user models.User
	if err := database.DB.Select("id", "status").First(&user, claims.UserID).Error; err != nil {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "invalid token")
		return
	}
	if user.Status != models.UserStatusActive {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "account is disabled")
		return
	}

	plan, _, err := h.membershipService.GetEffectivePlanByUserID(claims.UserID)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	// 2. (可选) 检查 Redis 白名单
	// if !h.authService.IsTokenActive(req.Token) { ... }

	response.Success(c, gin.H{
		"valid":    true,
		"username": claims.Username,
		"user_id":  claims.UserID,
		"plan": gin.H{
			"name":                   plan.Name,
			"max_total_concurrency":  plan.MaxTotalConcurrency,
			"max_tunnel_concurrency": plan.MaxTunnelConcurrency,
		},
	})
}
