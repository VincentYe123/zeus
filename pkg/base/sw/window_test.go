package sw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewSlidingWindow(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		w := NewSlidingWindow(time.Second*10, 2)
		w.Fail()
		w.Success()

		assert.Equal(t, int64(1), w.FailureCount())
		assert.Equal(t, int64(1), w.SuccessCount())
	})

	t.Run("slide", func(t *testing.T) {
		w := NewSlidingWindow(time.Second, 5)
		w.Fail()
		assert.Equal(t, int64(1), w.FailureCount())

		time.Sleep(time.Second * 5)
		w.Fail()
		assert.Equal(t, int64(1), w.FailureCount())
	})
}

func TestSlidingWindow_Slide(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		w := NewSlidingWindow(time.Second, 5)
		w.Fail()
		assert.Equal(t, int64(1), w.FailureCount())

		time.Sleep(time.Second * 5)
		assert.Equal(t, int64(1), w.FailureCount())
		w.Slide()
		assert.Equal(t, int64(0), w.FailureCount())
	})
}

func TestSlidingWindow_ErrorRate(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		w := NewSlidingWindow(time.Second*10, 2)
		w.Fail()
		w.Fail()
		w.Success()
		w.Success()

		assert.Equal(t, int64(2), w.FailureCount())
		assert.Equal(t, int64(2), w.SuccessCount())
		assert.Equal(t, 0.5, w.ErrorRate())
	})

	t.Run("empty", func(t *testing.T) {
		w := NewSlidingWindow(time.Second*10, 2)

		assert.Equal(t, int64(0), w.FailureCount())
		assert.Equal(t, int64(0), w.SuccessCount())
		assert.Equal(t, 0.0, w.ErrorRate())
	})
}

func TestSlidingWindow_Reset(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		w := NewSlidingWindow(time.Second*10, 2)
		w.Fail()
		w.Success()
		w.Reset()

		assert.Equal(t, int64(0), w.FailureCount())
		assert.Equal(t, int64(0), w.SuccessCount())
	})
}

func TestSlidingWindow_Increase(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		w := NewSlidingWindow(time.Second*10, 2)
		w.Increase()
		w.Increase()
		assert.Equal(t, int64(2), w.Count())

		w.Decrease()
		assert.Equal(t, int64(1), w.Count())
	})
}
