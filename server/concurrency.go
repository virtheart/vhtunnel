package server

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type ConcurrencyManager struct {
	mu           sync.Mutex
	userCounts   map[uint]int64
	tunnelCounts map[uint]int64
	activeConn   atomic.Int64
}

func NewConcurrencyManager() *ConcurrencyManager {
	return &ConcurrencyManager{
		userCounts:   make(map[uint]int64),
		tunnelCounts: make(map[uint]int64),
	}
}

func (m *ConcurrencyManager) ActiveConnCount() int {
	return int(m.activeConn.Load())
}

func (m *ConcurrencyManager) Acquire(userID uint, tunnelID uint, userLimit int, tunnelLimit int) (func(), error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if userLimit <= 0 || tunnelLimit <= 0 {
		return nil, fmt.Errorf("invalid concurrency limit")
	}

	userCount := m.userCounts[userID]
	tunnelCount := m.tunnelCounts[tunnelID]

	if int(userCount) >= userLimit {
		return nil, fmt.Errorf("user concurrency limit exceeded: %d/%d", userCount, userLimit)
	}
	if int(tunnelCount) >= tunnelLimit {
		return nil, fmt.Errorf("tunnel concurrency limit exceeded: %d/%d", tunnelCount, tunnelLimit)
	}

	m.userCounts[userID]++
	m.tunnelCounts[tunnelID]++
	m.activeConn.Add(1)

	var once sync.Once
	release := func() {
		once.Do(func() {
			m.mu.Lock()
			defer m.mu.Unlock()

			if m.userCounts[userID] > 0 {
				m.userCounts[userID]--
			}
			// Cleanup map entry if count is 0 to save memory? 
			// For now, keep it simple. If we want to clean up, we can do:
			if m.userCounts[userID] == 0 {
				delete(m.userCounts, userID)
			}

			if m.tunnelCounts[tunnelID] > 0 {
				m.tunnelCounts[tunnelID]--
			}
			if m.tunnelCounts[tunnelID] == 0 {
				delete(m.tunnelCounts, tunnelID)
			}

			m.activeConn.Add(-1)
		})
	}

	return release, nil
}

func (m *ConcurrencyManager) GetUserCounts() map[uint]int64 {
	m.mu.Lock()
	defer m.mu.Unlock()

	counts := make(map[uint]int64, len(m.userCounts))
	for k, v := range m.userCounts {
		if v > 0 {
			counts[k] = v
		}
	}
	return counts
}
