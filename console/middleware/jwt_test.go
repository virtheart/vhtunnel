package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"vhtunnel/console/config"
	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestJWTAuth_RejectsRefreshToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	config.GlobalConfig.JWT.Secret = "test-secret"

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db error: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatalf("migrate error: %v", err)
	}
	database.DB = db
	if err := database.DB.Create(&models.User{ID: 1, Username: "u", Password: "x", Type: models.UserTypeUser, Status: models.UserStatusActive}).Error; err != nil {
		t.Fatalf("create user error: %v", err)
	}

	accessToken, refreshToken, err := GenerateToken(1, "u", "user")
	if err != nil {
		t.Fatalf("GenerateToken error: %v", err)
	}

	r := gin.New()
	r.GET("/protected", JWTAuth(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+refreshToken)
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for refresh token, got %d", rr.Code)
	}

	rr2 := httptest.NewRecorder()
	req2, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	req2.Header.Set("Authorization", "Bearer "+accessToken)
	r.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200 for access token, got %d", rr2.Code)
	}
}
