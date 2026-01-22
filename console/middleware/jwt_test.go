package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"vhtunnel/console/config"

	"github.com/gin-gonic/gin"
)

func TestJWTAuth_RejectsRefreshToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	config.GlobalConfig.JWT.Secret = "test-secret"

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

