package middleware

import (
	"net"
	"net/http"
	"time"

	"github.com/ramires/go-lab-rate-limiter/limiter"
)

type RateLimiterConfig struct {
	IPLimit        int
	IPBlockTime    time.Duration
	TokenLimit     int
	TokenBlockTime time.Duration
}

func NewMiddleware(rl *limiter.RateLimiter, cfg RateLimiterConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var key string
			var limit int
			var blockTime time.Duration

			token := r.Header.Get("API_KEY")
			if token != "" {
				key = "token:" + token
				limit = cfg.TokenLimit
				blockTime = cfg.TokenBlockTime
			} else {
				ip, _, _ := net.SplitHostPort(r.RemoteAddr)
				key = "ip:" + ip
				limit = cfg.IPLimit
				blockTime = cfg.IPBlockTime
			}

			allowed, _ := rl.Allow(r.Context(), key, limit, blockTime)
			if !allowed {
				http.Error(w, "you have reached the maximum number of requests or actions allowed within a certain time frame", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
