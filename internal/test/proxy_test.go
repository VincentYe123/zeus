package test

import (
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestInitUnitProxy(t *testing.T) {
	configPath := filepath.Join("..", "..", UnitConfigPath)

	cases := []SyncUnitCase{
		{
			"queue",
			func(t *testing.T) {
				proxy, cfg := InitUnitProxy(configPath, "queue")
				assert.NotNil(t, proxy)
				assert.NotNil(t, cfg)

				_, err := net.DialTimeout("tcp", proxyServerAddress, time.Second*3)
				assert.NoError(t, err)

				CloseUnitProxy()
			},
		},
		{
			"multi",
			func(t *testing.T) {
				proxy, cfg := InitUnitProxy(configPath, "queue")
				assert.NotNil(t, proxy)
				assert.NotNil(t, cfg)

				assert.NotPanics(t, func() {
					proxy, cfg = InitUnitProxy(configPath, "queue")
					assert.NotNil(t, proxy)
					assert.NotNil(t, cfg)

					_, err := net.DialTimeout("tcp", proxyServerAddress, time.Second*3)
					assert.NoError(t, err)
				})

				CloseUnitProxy()
			},
		},
		{
			"invalid proxy",
			func(t *testing.T) {
				assert.Panics(t, func() {
					_, _ = InitUnitProxy(configPath, "unknown")
				})

				CloseUnitProxy()
			},
		},
	}

	RunSyncCases(t, cases...)
}
