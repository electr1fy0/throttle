package limiter

import (
	"fmt"
	"time"
)

type LogStore interface {
	Append(key string, ts time.Time)
	Range(key string, from time.Duration) []time.Time
	Count(key string, from time.Duration) int
}

type SlidingWindowLimiter struct {
	store  LogStore
	clock  Clock
	limit  int
	window time.Duration
}

func NewSlidingWindowLimiter(clock Clock, store LogStore, limit int, window time.Duration) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{
		store,
		clock,
		limit,
		window,
	}
}

func (l *SlidingWindowLimiter) Allow(userID string) bool {
	key := userID
	if l.store.Count(key, l.window) < l.limit {
		fmt.Println(l.limit, l.store.Range(key, l.window))
		l.store.Append(key, l.clock.Now())
		return true
	}

	return false
}
