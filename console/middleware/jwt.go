package middleware

import (
	"net/http"
	"strings"
	"time"

	"vhtunnel/console/config"
	"vhtunnel/console/database"
	"vhtunnel/console/models"
	"vhtunnel/console/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims 自定义 Claims
type JWTClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken 生成 JWT Token
func GenerateToken(userID uint, username, role string) (string, string, error) {
	// 默认过期时间处理
	expireHours := config.GlobalConfig.JWT.ExpireHours
	if expireHours <= 0 {
		expireHours = 24 // 默认24小时
	}

	refreshExpireHours := config.GlobalConfig.JWT.RefreshExpireHours
	if refreshExpireHours <= 0 {
		refreshExpireHours = 72 // 默认72小时
	}

	// 生成 Access Token
	claims := JWTClaims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "vhtunnel-console",
			Subject:   "access",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString([]byte(config.GlobalConfig.JWT.Secret))
	if err != nil {
		return "", "", err
	}

	// 生成 Refresh Token
	refreshClaims := JWTClaims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(refreshExpireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "vhtunnel-console",
			Subject:   "refresh",
		},
	}

	refreshTokenToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshToken, err := refreshTokenToken.SignedString([]byte(config.GlobalConfig.JWT.Secret))
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// ParseToken 解析 Token
func ParseToken(tokenString string) (*JWTClaims, error) {
	claims := &JWTClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			return []byte(config.GlobalConfig.JWT.Secret), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}

// JWTAuth JWT 认证中间件
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "Authorization header is required")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "Authorization header format must be Bearer {token}")
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims := &JWTClaims{}

		token, err := jwt.ParseWithClaims(
			tokenString,
			claims,
			func(token *jwt.Token) (interface{}, error) {
				return []byte(config.GlobalConfig.JWT.Secret), nil
			},
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		)

		if err != nil || !token.Valid {
			response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "Invalid or expired token")
			c.Abort()
			return
		}

		if claims.Subject != "access" {
			response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "Invalid or expired token")
			c.Abort()
			return
		}

		var user models.User
		if err := database.DB.Select("id", "status").First(&user, claims.UserID).Error; err != nil {
			response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "Invalid or expired token")
			c.Abort()
			return
		}
		if user.Status != models.UserStatusActive {
			response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "account is disabled")
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)

		c.Next()
	}
}
