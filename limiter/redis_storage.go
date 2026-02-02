package limiter

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage(client *redis.Client) *RedisStorage {
	return &RedisStorage{client: client}
}

func (s *RedisStorage) Get(ctx context.Context, key string) (int, bool, error) {
	blocked, _ := s.client.Exists(ctx, "block:"+key).Result()
	if blocked > 0 {
		return 0, true, nil
	}
	_, err := s.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return 0, false, nil
	}
	return 0, false, err // Retornamos 0, a contagem real é feita no Increment
}

func (s *RedisStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	count, err := s.client.Incr(ctx, key).Result()
	if count == 1 {
		s.client.Expire(ctx, key, window)
	}
	return int(count), err
}

func (s *RedisStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	return s.client.Set(ctx, "block:"+key, "true", duration).Err()
}
