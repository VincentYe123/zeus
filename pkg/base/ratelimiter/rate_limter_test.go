package ratelimiter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSimpleExponentialRateLimiter(t *testing.T) {
	t.Run("default SimpleExponentialRateLimiter", func(t *testing.T) {
		rl := DefaultSimpleExponentialRateLimiter()
		d1 := rl.When(nil)
		assert.Equal(t, time.Second, d1)
		assert.Equal(t, 1, rl.NumRequeues(nil))
		d2 := rl.When(nil)
		assert.Equal(t, 2*time.Second, d2)
		assert.Equal(t, 2, rl.NumRequeues(nil))
		rl.Forget(nil)
	})

	t.Run("customized SimpleExponentialRateLimiter", func(t *testing.T) {
		rl := NewSimpleExponentialRateLimiter(2*time.Second, 3*time.Second)
		d1 := rl.When(nil)
		assert.Equal(t, 2*time.Second, d1)
		assert.Equal(t, 1, rl.NumRequeues(nil))
		d2 := rl.When(nil)
		assert.Equal(t, 3*time.Second, d2)
		assert.Equal(t, 2, rl.NumRequeues(nil))
		rl.Forget(nil)
	})
}
