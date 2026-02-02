package limiter

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRateLimiter_Logic(t *testing.T) {
	// Setup with In-Memory for speed and isolation
	storage := NewInMemoryStorage()
	rl := NewRateLimiter(storage)
	ctx := context.Background()
	key := "test-user-123"
	limit := 3
	blockTime := 2 * time.Second

	// 1. Should allow up to the limit
	for i := 0; i < limit; i++ {
		allowed, err := rl.Allow(ctx, key, limit, blockTime)
		assert.NoError(t, err)
		assert.True(t, allowed, "Should allow request #%d", i+1)
	}

	// 2. Should block the next request
	allowed, err := rl.Allow(ctx, key, limit, blockTime)
	assert.NoError(t, err)
	assert.False(t, allowed, "Should block request after limit is reached")

	// 3. Should still be blocked after 1 second
	time.Sleep(1 * time.Second)
	allowed, _ = rl.Allow(ctx, key, limit, blockTime)
	assert.False(t, allowed, "Should still be blocked within the block duration")

	// 4. Should allow again after block duration expires
	time.Sleep(1500 * time.Millisecond)
	allowed, _ = rl.Allow(ctx, key, limit, blockTime)
	assert.True(t, allowed, "Should allow requests after block duration expires")
}
