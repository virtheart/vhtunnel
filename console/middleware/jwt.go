package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"vhtunnel/console/config"
)

// Claims JWT 声明结构体
// 用于存储 JWT Token 中的用户信息
// 继承 jwt.RegisteredClaims 以支持标准的 JWT 声明（如过期时间、签发时间等）
type Claims struct {
	UserID               uint   `json:"user_id"`  // 用户 ID
	Username             string `json:"username"` // 用户名
	Role                 string `json:"role"`     // 用户角色（admin/user）
	jwt.RegisteredClaims        // JWT 标准声明
}

// GenerateToken 生成 JWT Token
// 参数:
//   - userID: 用户 ID
//   - username: 用户名
//   - role: 用户角色（admin/user）
//
// 返回:
//   - string: JWT Token 字符串
//   - error: 生成失败时返回错误
//
// 说明:
//
//	使用 HS256 算法签名，Token 有效期由配置文件中的 JWT.ExpireHours 决定
func GenerateToken(userID uint, username, role string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.GlobalConfig.JWT.Secret))
}

// ParseToken 解析 JWT Token
// 参数:
//   - tokenString: JWT Token 字符串
//
// 返回:
//   - *Claims: 解析后的用户声明
//   - error: 解析失败时返回错误（如签名无效、Token 过期等）
//
// 说明:
//
//	使用配置文件中的 JWT.Secret 验证 Token 签名
func ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.GlobalConfig.JWT.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrSignatureInvalid
}

// AuthMiddleware JWT 认证中间件
//
// 功能:
//  1. 从请求头获取 Authorization Token
//  2. 验证 Token 格式（必须是 "Bearer <token>"）
//  3. 解析和验证 Token 签名
//  4. 将用户信息（user_id, username, role）存入上下文
//
// 如果认证失败，返回 401 未授权错误
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			c.Abort()
			return
		}

		claims, err := ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// AdminMiddleware 管理员权限中间件
//
// 功能:
//
//	检查上下文中用户的角色是否为 "admin"
//	如果不是管理员，返回 403 权限不足错误
//
// 注意:
//
//	必须在 AuthMiddleware 之后使用，因为需要从上下文中获取 role 信息
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			c.Abort()
			return
		}
		c.Next()
	}
}
