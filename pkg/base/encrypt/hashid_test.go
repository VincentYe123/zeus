package encrypt

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEncodeID(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		data, err := EncodeID("normal", 1)
		assert.Nil(t, err)
		assert.NotEqual(t, "1", data)
	})
}

func TestDecodeID(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		data, err := EncodeID("normal", 1)
		assert.Nil(t, err)

		id, err := DecodeID("normal", data)
		assert.Nil(t, err)
		assert.Equal(t, 1, id)
	})
	t.Run("empty", func(t *testing.T) {
		_, err := DecodeID("normal", "1")
		assert.NotNil(t, err)
	})
	t.Run("error", func(t *testing.T) {
		_, err := DecodeID("normal", "")
		assert.NotNil(t, err)
	})
}
