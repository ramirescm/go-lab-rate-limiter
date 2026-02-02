package limiter

import (
	"context"
	"sync"
	"time"
)

type InMemoryStorage struct {
	mu      sync.RWMutex
	counts  map[string]int
	blocked map[string]time.Time
}

func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		counts:  make(map[string]int),
		blocked: make(map[string]time.Time),
	}
}

func (s *InMemoryStorage) Get(ctx context.Context, key string) (int, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Verifica se ainda está bloqueado
	if until, exists := s.blocked[key]; exists {
		if time.Now().Before(until) {
			return 0, true, nil
		}
	}
	return s.counts[key], false, nil
}

func (s *InMemoryStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.counts[key]++
	// Lógica simples de reset após a janela
	go func() {
		time.Sleep(window)
		s.mu.Lock()
		s.counts[key]--
		s.mu.Unlock()
	}()
	return s.counts[key], nil
}

func (s *InMemoryStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.blocked[key] = time.Now().Add(duration)
	return nil
}
