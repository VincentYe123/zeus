package goroutine

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInit(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		Init(&Config{})
		assert.NotNil(t, conf.Config)
		assert.Equal(t, defaultPattern, conf.Config.StdoutPattern)
		assert.Equal(t, _infoFile, conf.Config.OutFile)
		assert.Equal(t, defaultPattern, conf.Config.OutPattern)
	})
}

func TestClose(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		err := Close()
		assert.NoError(t, err)
	})
}
