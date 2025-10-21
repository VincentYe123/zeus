package runtime

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetFullCallers(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		callers := GetFullCallers()
		assert.Equal(t, true, len(callers) >= 3)
		assert.Equal(t, true, strings.Contains(callers[2], "base/runtime/caller_test.go"))
	})
}

func TestGetCaller(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		result := GetCaller(1)
		assert.Equal(t, true, strings.Contains(result, "base/runtime/caller_test.go"))
	})

	t.Run("out of range", func(t *testing.T) {
		result := GetCaller(100)
		assert.Equal(t, "unknown:0", result)
	})
}

func TestGetDefaultFilterCallers(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		result := GetDefaultFilterCallers()
		assert.Equal(t, true, strings.Contains(result, "base/runtime/caller_test.go"))
	})
}

func TestGetFilterCallers(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		result := GetFilterCallers(DefaultFilterCaller)
		assert.Equal(t, true, strings.Contains(result, "base/runtime/caller_test.go"))
	})

	t.Run("filter all go file", func(t *testing.T) {
		result := GetFilterCallers([]string{`.go`})
		assert.Equal(t, "[]", result)
	})
}
