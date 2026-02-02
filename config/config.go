package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	IPLimit            int
	IPBlockDuration    time.Duration
	TokenLimit         int
	TokenBlockDuration time.Duration
	RedisHost          string
	RedisPort          string
}

func LoadConfig() (*Config, error) {
	// Carrega o arquivo .env para o sistema
	godotenv.Load()

	return &Config{
		IPLimit:            getEnvInt("IP_LIMIT", 5),
		IPBlockDuration:    getEnvDuration("IP_BLOCK_DURATION", "300s"),
		TokenLimit:         getEnvInt("TOKEN_LIMIT", 10),
		TokenBlockDuration: getEnvDuration("TOKEN_BLOCK_DURATION", "600s"),
		RedisHost:          os.Getenv("REDIS_HOST"),
		RedisPort:          os.Getenv("REDIS_PORT"),
	}, nil
}

// Auxiliares para conversão de tipos
func getEnvInt(key string, fallback int) int {
	val := os.Getenv(key)
	if i, err := strconv.Atoi(val); err == nil {
		return i
	}
	return fallback
}

func getEnvDuration(key string, fallback string) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		val = fallback
	}
	d, _ := time.ParseDuration(val)
	return d
}
