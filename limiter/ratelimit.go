package limiter

import (
	"context"
	"net/http"
	"time"
)

type RateLimiter struct {
	storage Storage
}

func NewRateLimiter(s Storage) *RateLimiter {
	return &RateLimiter{storage: s}
}

func (rl *RateLimiter) Allow(ctx context.Context, key string, limit int, blockDuration time.Duration) (bool, error) {
	count, isBlocked, err := rl.storage.Get(ctx, key)

	if err != nil {
		return false, err
	}

	if isBlocked {
		return false, nil
	}

	if count >= limit {
		rl.storage.Block(ctx, key, blockDuration)
		return false, nil
	}

	_, err = rl.storage.Increment(ctx, key, time.Second)
	return true, err
}

func Middleware(rl *RateLimiter, ipLimit int, ipBlock time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.RemoteAddr

			allowed, _ := rl.Allow(r.Context(), key, ipLimit, ipBlock)
			if !allowed {
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
