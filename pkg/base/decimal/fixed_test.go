package decimal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToFixed(t *testing.T) {
	t.Run("0 digit", func(t *testing.T) {
		n := 1.123
		n, err := ToFixed(0, n)
		assert.Nil(t, err)
		assert.Equal(t, float64(1), n)
	})

	t.Run("1 digit", func(t *testing.T) {
		n := 1.123
		n, err := ToFixed(1, n)
		assert.Nil(t, err)
		assert.Equal(t, 1.1, n)
	})

	t.Run("3 digit", func(t *testing.T) {
		n := 1.1234567
		n, err := ToFixed(3, n)
		assert.Nil(t, err)
		assert.Equal(t, 1.123, n)
	})

	t.Run("int number", func(t *testing.T) {
		n := 1.0
		n, err := ToFixed(1, n)
		assert.Nil(t, err)
		assert.Equal(t, 1.0, n)
	})

	t.Run("negative number", func(t *testing.T) {
		n := -1.1234567
		n, err := ToFixed(1, n)
		assert.Nil(t, err)
		assert.Equal(t, -1.1, n)
	})
}
