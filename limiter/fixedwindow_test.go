package limiter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func (m *MockClock) Now() time.Time          { return m.current }
func (m *MockClock) Advance(d time.Duration) { m.current = m.current.Add(d) }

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
	// fmt.Println(clock.Now())
	assert.True(t, l.Allow("user:1"))
	assert.True(t, l.Allow("user:1"))
	assert.True(t, l.Allow("user:1"))
}
