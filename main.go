package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-redis/redis/v8"
	"github.com/ramires/go-lab-rate-limiter/config"
	"github.com/ramires/go-lab-rate-limiter/limiter"
	"github.com/ramires/go-lab-rate-limiter/middleware"
)

func main() {
	cfg, _ := config.LoadConfig()

	var store limiter.Storage
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisHost + ":" + cfg.RedisPort,
	})

	// Check Redis Connection
	if err := rdb.Ping(context.Background()).Err(); err == nil {
		fmt.Println("Conectado ao Redis")
		store = limiter.NewRedisStorage(rdb)
	} else {
		fmt.Println("Redis offline, using InMemoryStorage")
		store = limiter.NewInMemoryStorage()
	}

	rl := limiter.NewRateLimiter(store)
	mux := http.NewServeMux()

	midConfig := middleware.RateLimiterConfig{
		IPLimit:        cfg.IPLimit,
		IPBlockTime:    cfg.IPBlockDuration,
		TokenLimit:     cfg.TokenLimit,
		TokenBlockTime: cfg.TokenBlockDuration,
	}

	// Handler Hello World
	helloHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World!"))
	})

	// Applying Middleware
	mux.Handle("/hello", middleware.NewMiddleware(rl, midConfig)(helloHandler))

	fmt.Println("Server on port :8080")
	http.ListenAndServe(":8080", mux)
}
