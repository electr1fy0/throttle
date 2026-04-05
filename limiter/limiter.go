package limiter

import (
	"fmt"
	"time"
)

type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func (r RealClock) Now() time.Time { return time.Now() }

type Store interface {
	Increment(key string, ttl time.Duration) int
}

type RedisStore struct {
	// later
}

type FixedWindowLimiter struct {
	limit  int
	window time.Duration
	clock  Clock
	store  Store
}

// Every user gets a counter per window
// Reset counter as window expires
func (l *FixedWindowLimiter) Allow(userID string) bool {
	windowID := fmt.Sprintf("meow-%d", 01)

	key := userID + ":" + windowID
	cnt := l.store.Increment(key, l.window)
	if cnt > l.limit {
		return false
	}

	return true
}

func NewFixedWindowLimiter(limit int, window time.Duration, clock Clock, store Store) *FixedWindowLimiter {
	return &FixedWindowLimiter{
		limit, window, clock, store,
	}
}
