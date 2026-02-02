package limiter

import (
	"context"
	"time"
)

// Storage defines the required behavior for the rate limiter storage
type Storage interface {
	// Get > returns the current count and checks if the ID is blacklisted/block
	Get(ctx context.Context, key string) (count int, isBlocked bool, err error)
	// Increment > increments the request count by one within a specific time window.
	Increment(ctx context.Context, key string, window time.Duration) (int, error)
	// Block > black list the ID for a specific duration
	Block(ctx context.Context, key string, duration time.Duration) error
}
