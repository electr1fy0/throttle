package limiter

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type SlidingMockStore struct {
	data  map[string][]time.Time
	clock Clock
}

func (s *SlidingMockStore) Append(key string, ts time.Time) {
	s.data[key] = append(s.data[key], ts)
}

func (s *SlidingMockStore) Range(key string, from time.Duration) (filtered []time.Time) {
	cutOff := s.clock.Now().Add(-from)
	for _, event := range s.data[key] {
		if event.After(cutOff) {
			fmt.Println("eve", event)
			filtered = append(filtered, event)
		}
	}
	return
}

func (s *SlidingMockStore) Count(key string, from time.Duration) int {
	events := s.Range(key, from)

	return len(events)
}

func NewSlidingMockStore() *SlidingMockStore {
	return &SlidingMockStore{
		data:  make(map[string][]time.Time),
		clock: &MockClock{},
	}
}

func TestSlidingWindow(t *testing.T) {
	store := NewSlidingMockStore()
	clock := &MockClock{current: time.Unix(0, 0)}

	l := NewSlidingWindowLimiter(clock, store, 3, 1*time.Second)
	assert.True(t, l.Allow("user:1"))
	assert.True(t, l.Allow("user:1"))
	assert.True(t, l.Allow("user:1"))
	assert.False(t, l.Allow("user:1"))

	// time
	clock.Advance(1001 * time.Second)
}

func TestSlidingWindowReset(t *testing.T) {
	clock := &MockClock{time.Unix(0, 0)}
	store := &SlidingMockStore{
		data:  make(map[string][]time.Time),
		clock: clock,
	}
	l := NewSlidingWindowLimiter(clock, store, 3, 1*time.Second)
	assert.True(t, l.Allow("user:1"))
	assert.True(t, l.Allow("user:1"))
	assert.True(t, l.Allow("user:1"))

	clock.Advance(1004 * time.Second)
	assert.True(t, l.Allow("user:1"))
}

func TestSlidingWindowBorder(t *testing.T) {
	clock := &MockClock{time.Unix(0, 0)}
	store := &SlidingMockStore{
		data:  make(map[string][]time.Time),
		clock: clock,
	}

	l := NewSlidingWindowLimiter(clock, store, 3, 1*time.Second)
	clock.Advance(900 * time.Millisecond)
	assert.True(t, l.Allow("user:1"))
	assert.True(t, l.Allow("user:1"))
	assert.True(t, l.Allow("user:1"))
	clock.Advance(102 * time.Millisecond)
	assert.False(t, l.Allow("user:1"))
}
