package limiter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type MockTokenBucketStore struct {
	buckets map[string]Bucket
}

func (m MockTokenBucketStore) Get(userID string) (Bucket, bool) {

	buck, ok := m.buckets[userID]
	return buck, ok

}
func (m MockTokenBucketStore) Set(userID string, bucket Bucket) {
	m.buckets[userID] = bucket
}

func TestTokenBucket(t *testing.T) {
	store := MockTokenBucketStore{buckets: make(map[string]Bucket)}
	clock := &MockClock{
		current: time.Unix(0, 0),
	}
	limiter := NewTokenBucketLimiter(store, clock, 3, 0.5)

	// usual limiting
	assert.True(t, limiter.Allow("user1"))

	assert.True(t, limiter.Allow("user1"))
	assert.True(t, limiter.Allow("user1"))

	assert.False(t, limiter.Allow("user1"))

	// after 2 seconds
	clock.Advance(1 * time.Second)
	clock.Advance(1 * time.Second)

	assert.True(t, limiter.Allow("user1"))
	assert.False(t, limiter.Allow("user1"))

	// partial
	clock.Advance(1 * time.Second)
	assert.False(t, limiter.Allow("user1"))
}
