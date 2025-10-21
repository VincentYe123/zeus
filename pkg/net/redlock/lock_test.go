package redlock

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	t.Run("default config", func(t *testing.T) {
		assert.NotPanics(t, func() {
			client := New(&Config{}, pool)
			c := client.config

			assert.NotNil(t, c.Config)
			assert.Equal(t, defaultPattern, c.Config.StdoutPattern)
			assert.Equal(t, defaultPattern, c.Config.OutPattern)
			assert.Equal(t, _infoFile, c.Config.OutFile)
		})
	})
}

func TestRedLock_NewMutex(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := New(&globalConfig, pool)
		m := client.NewMutex(time.Now().String())
		assert.NotNil(t, m)
	})
}
