package limiter

import (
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

type Entry struct {
	value     int
	expiresAt time.Time
}

type MemoryStore struct {
	data  map[string]*Entry
	clock Clock
}
type FixedWindowLimiter struct {
	limit  int
	window time.Duration
	clock  Clock
	store  Store
}

// Every user gets a counter per window
// Reset counter as window expires

func (s *MemoryStore) Increment(key string, ttl time.Duration) int {
	entry, ok := s.data[key]

	if !ok || s.clock.Now().After(entry.expiresAt) {
		s.data[key] = &Entry{value: 1, expiresAt: s.clock.Now().Add(ttl)}
	} else {
		s.data[key].value++
	}

	return s.data[key].value
}

func (l *FixedWindowLimiter) Allow(userID string) bool {
	cnt := l.store.Increment(userID, l.window)
	return cnt <= l.limit
}

func NewFixedWindowLimiter(limit int, window time.Duration, clock Clock, store Store) *FixedWindowLimiter {
	return &FixedWindowLimiter{
		limit, window, clock, store,
	}
}
