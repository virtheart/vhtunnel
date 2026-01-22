package server

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConcurrencyManager_Acquire(t *testing.T) {
	cm := NewConcurrencyManager()

	// 1. Basic Acquire
	release, err := cm.Acquire(1, 100, 10, 5)
	assert.NoError(t, err)
	assert.NotNil(t, release)
	assert.Equal(t, 1, cm.ActiveConnCount())

	// 2. Release
	release()
	assert.Equal(t, 0, cm.ActiveConnCount())
}

func TestConcurrencyManager_Limits(t *testing.T) {
	cm := NewConcurrencyManager()
	userLimit := 2
	tunnelLimit := 2

	// Acquire 1
	r1, err := cm.Acquire(1, 100, userLimit, tunnelLimit)
	assert.NoError(t, err)

	// Acquire 2
	r2, err := cm.Acquire(1, 100, userLimit, tunnelLimit)
	assert.NoError(t, err)

	// Acquire 3 (Should fail)
	_, err = cm.Acquire(1, 100, userLimit, tunnelLimit)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "limit exceeded")

	r1()
	r2()
}

func TestConcurrencyManager_Concurrent(t *testing.T) {
	cm := NewConcurrencyManager()
	var wg sync.WaitGroup
	count := 100
	userLimit := 200
	tunnelLimit := 200

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			release, err := cm.Acquire(1, 1, userLimit, tunnelLimit)
			if err == nil {
				defer release()
			}
		}()
	}

	wg.Wait()
	assert.Equal(t, 0, cm.ActiveConnCount())
}
