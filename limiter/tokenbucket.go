package limiter

import (
	"fmt"
	"time"
)

type Bucket struct {
	tokens     float64
	lastRefill time.Time
}

type TokenBucketStore interface {
	Get(key string) (Bucket, bool)
	Set(key string, bucket Bucket)
}

type TokenBucketLimiter struct {
	store      TokenBucketStore
	clock      Clock
	capacity   float64
	refillRate float64
}

func (l *TokenBucketLimiter) Allow(userID string) bool {
	now := l.clock.Now()
	bucket, exists := l.store.Get(userID)

	if !exists {
		bucket = Bucket{tokens: l.capacity, lastRefill: now}
	}

	elapsed := now.Sub(bucket.lastRefill).Seconds()
	bucket.tokens += elapsed * l.refillRate
	bucket.lastRefill = now

	fmt.Println(bucket.tokens)
	if bucket.tokens < 1 {
		l.store.Set(userID, bucket)

		return false
	}

	bucket.tokens--

	l.store.Set(userID, bucket)
	return true
}

func NewTokenBucketLimiter(store TokenBucketStore, clock Clock, capacity float64, refillRate float64) *TokenBucketLimiter {

	return &TokenBucketLimiter{
		store, clock, capacity, refillRate,
	}
}
