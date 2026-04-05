package limiter

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type Entry struct {
	value     int
	expiresAt time.Time
}

type MemoryStore struct {
	data  map[string]*Entry
	clock Clock
}

func (m *MockClock) Now() time.Time          { return m.current }
func (m *MockClock) Advance(d time.Duration) { m.current = m.current.Add(d) }

func (s *MemoryStore) Increment(key string, ttl time.Duration) int {
	entry, ok := s.data[key]

	if !ok || s.clock.Now().After(entry.expiresAt) {
		s.data[key] = &Entry{value: 1, expiresAt: s.clock.Now().Add(ttl)}
	} else {
		s.data[key].value++
	}

	return s.data[key].value
}

type MockClock struct{ current time.Time }

func NewMemoryStore(clock Clock) MemoryStore {
	return MemoryStore{
		data:  make(map[string]*Entry),
		clock: clock,
	}
}

func TestFixedWindow(t *testing.T) {
	clock := &MockClock{current: time.Unix(0, 0)}
	store := NewMemoryStore(clock)
	l := NewFixedWindowLimiter(3, time.Second, clock, &store)

	assert.True(t, l.Allow("user:1"))
	assert.True(t, l.Allow("user:1"))
	assert.True(t, l.Allow("user:1"))
	assert.False(t, l.Allow("user:1"))

	clock.Advance(1001 * time.Millisecond)
	fmt.Println(clock.Now())
	assert.True(t, l.Allow("user:1"))
	assert.True(t, l.Allow("user:1"))
	assert.True(t, l.Allow("user:1"))
}
