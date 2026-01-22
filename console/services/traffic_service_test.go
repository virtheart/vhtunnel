package services

import (
	"testing"
	"time"
	"vhtunnel/console/database"
	"vhtunnel/console/models"

	"github.com/stretchr/testify/assert"
)

func TestTrafficService_GetUserTotalTraffic(t *testing.T) {
	setupTestDB()
	s := NewTrafficService()

	// Setup User
	user := &models.User{Username: "testuser"}
	database.DB.Create(user)

	// Setup Tunnels
	t1 := &models.Tunnel{UserID: user.ID, Name: "t1"}
	t2 := &models.Tunnel{UserID: user.ID, Name: "t2"}
	database.DB.Create(t1)
	database.DB.Create(t2)

	// Setup Traffic (within last 24h)
	now := time.Now()
	recent := now.Add(-1 * time.Hour)
	
	// Tunnel 1: 100 In, 200 Out
	database.DB.Create(&models.TrafficHourly{
		TunnelID:  t1.ID,
		StartTime: recent,
		BytesIn:   100,
		BytesOut:  200,
	})

	// Tunnel 2: 300 In, 400 Out
	database.DB.Create(&models.TrafficHourly{
		TunnelID:  t2.ID,
		StartTime: recent,
		BytesIn:   300,
		BytesOut:  400,
	})

	// Setup Old Traffic (older than 24h) - should be ignored
	old := now.Add(-25 * time.Hour)
	database.DB.Create(&models.TrafficHourly{
		TunnelID:  t1.ID,
		StartTime: old,
		BytesIn:   1000,
		BytesOut:  2000,
	})

	t.Run("Get Total Traffic", func(t *testing.T) {
		in, out, err := s.GetUserTotalTraffic(user.ID)
		assert.NoError(t, err)
		assert.Equal(t, int64(400), in)  // 100 + 300
		assert.Equal(t, int64(600), out) // 200 + 400
	})
}

func TestTrafficService_GetHistoryTraffic(t *testing.T) {
	setupTestDB()
	s := NewTrafficService()

	// Setup Tunnel
	t1 := &models.Tunnel{UserID: 1, Name: "t1"}
	database.DB.Create(t1)

	now := time.Now()
	// Record 1
	database.DB.Create(&models.TrafficHourly{
		TunnelID:  t1.ID,
		StartTime: now.Add(-2 * time.Hour),
		BytesIn:   100,
	})
	// Record 2
	database.DB.Create(&models.TrafficHourly{
		TunnelID:  t1.ID,
		StartTime: now.Add(-1 * time.Hour),
		BytesIn:   200,
	})

	t.Run("Get History", func(t *testing.T) {
		logs, err := s.GetHistoryTraffic(t1.ID)
		assert.NoError(t, err)
		assert.Len(t, logs, 2)
		// Ordered by time asc
		assert.Equal(t, int64(100), logs[0].BytesIn)
		assert.Equal(t, int64(200), logs[1].BytesIn)
	})
}
