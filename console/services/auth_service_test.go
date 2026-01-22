package services

import (
	"testing"
	"vhtunnel/console/config"
	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func init() {
	// Initialize config for JWT
	config.GlobalConfig.JWT.Secret = "test-secret"
	config.GlobalConfig.JWT.ExpireHours = 1
	config.GlobalConfig.JWT.RefreshExpireHours = 2
	config.GlobalConfig.Security.FieldEncryptKey = "test-encrypt-key-32-bytes-long!!"
}

func TestAuthService_Register(t *testing.T) {
	setupTestDB()
	s := NewAuthService()

	// Seed default plan
	defaultPlan := &models.MembershipPlan{
		Name:      "Free",
		IsDefault: true,
	}
	database.DB.Create(defaultPlan)

	t.Run("Register Success", func(t *testing.T) {
		user, err := s.Register("newuser", "password123", "test@example.com", "127.0.0.1")
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, "newuser", user.Username)

		// Verify Membership
		var m models.UserMembership
		err = database.DB.Where("user_id = ?", user.ID).First(&m).Error
		assert.NoError(t, err)
		assert.Equal(t, defaultPlan.ID, m.PlanID)

		// Verify Realname
		var r models.UserRealname
		err = database.DB.Where("user_id = ?", user.ID).First(&r).Error
		assert.NoError(t, err)
	})

	t.Run("Register Duplicate Username", func(t *testing.T) {
		_, err := s.Register("newuser", "pass", "email", "127.0.0.1")
		assert.Error(t, err)
		assert.Equal(t, "username already exists", err.Error())
	})
}

func TestAuthService_Login(t *testing.T) {
	setupTestDB()
	s := NewAuthService()

	// Create user manually
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	user := &models.User{
		Username: "loginuser",
		Password: string(hashedPassword),
		Type:     models.UserTypeUser,
		Status:   models.UserStatusActive,
	}
	database.DB.Create(user)

	t.Run("Login Success", func(t *testing.T) {
		access, refresh, u, err := s.Login("loginuser", "password123", "127.0.0.1")
		assert.NoError(t, err)
		assert.NotEmpty(t, access)
		assert.NotEmpty(t, refresh)
		assert.Equal(t, user.ID, u.ID)
	})

	t.Run("Login Invalid Password", func(t *testing.T) {
		_, _, _, err := s.Login("loginuser", "wrongpass", "127.0.0.1")
		assert.Error(t, err)
		assert.Equal(t, "invalid credentials", err.Error())
	})

	t.Run("Login User Not Found", func(t *testing.T) {
		_, _, _, err := s.Login("unknown", "password", "127.0.0.1")
		assert.Error(t, err)
		assert.Equal(t, "invalid credentials", err.Error())
	})
}
