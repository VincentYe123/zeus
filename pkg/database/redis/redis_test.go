package redis

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	toxiproxy "github.com/Shopify/toxiproxy/client"
	"github.com/stretchr/testify/assert"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

var (
	globalConfig Config
	toxiProxy    *toxiproxy.Proxy

	globalTraceConfig tracing.Config
)

func TestMain(m *testing.M) {
	var unitConfig *test.UnitConfig
	toxiProxy, unitConfig = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"database.redis",
	)

	globalConfig = Config{
		PoolConfig: &PoolConfig{
			Active:      10,
			Idle:        10,
			IdleTimeout: ctime.Duration(time.Hour * 2),
		},
		MetricsInterval: ctime.Duration(time.Second),
		DB:              unitConfig.Redis.DB,
		Endpoint: &EndpointConfig{
			Address: unitConfig.Redis.Address,
			Port:    unitConfig.Redis.Port,
		},
		Auth: unitConfig.Redis.Auth,
		Config: &render.Config{
			Stdout: true,
		},
	}

	// 链路追踪单测
	globalTraceConfig = tracing.Config{
		AppName: "z-boot-test",
		Sampler: &tracing.SamplerConfig{
			Param: 1,
		},
		Reporter: &tracing.ReporterConfig{
			CollectorEndpoint: unitConfig.Trace.CollectorEndpoint,
		},
		Config: &render.Config{
			Stdout: true,
		},
		Span: &tracing.SpanConfig{Verbose: true},
	}

	code := m.Run()

	test.CloseUnitProxy()

	os.Exit(code)
}

func TestNewPool(t *testing.T) {
	t.Run("invalid config", func(t *testing.T) {
		assert.Panics(t, func() {
			_ = NewRedis(nil)
		})

		assert.Panics(t, func() {
			_ = NewRedis(&Config{
				Endpoint: globalConfig.Endpoint,
			})
		})

		assert.Panics(t, func() {
			_ = NewRedis(&Config{
				Endpoint: nil,
			})
		})

		assert.Panics(t, func() {
			_ = NewRedis(&Config{
				Endpoint: globalConfig.Endpoint,
			})
		})
	})

	t.Run("default config", func(t *testing.T) {
		assert.NotPanics(t, func() {
			client := NewRedis(&Config{
				Endpoint:   globalConfig.Endpoint,
				Auth:       globalConfig.Auth,
				PoolConfig: &PoolConfig{},
			})
			c := client.config

			assert.NotNil(t, c.Config)
			assert.Equal(t, defaultPattern, c.Config.StdoutPattern)
			assert.Equal(t, defaultPattern, c.Config.OutPattern)
			assert.Equal(t, _infoFile, c.Config.OutFile)
			assert.Equal(t, ctime.Duration(DefaultConnectTimeout), c.ConnectTimeout)
			assert.Equal(t, ctime.Duration(DefaultReadTimeout), c.ReadTimeout)
			assert.Equal(t, ctime.Duration(DefaultWriteTimeout), c.WriteTimeout)
			assert.Equal(t, ctime.Duration(DefaultMetricsInterval), c.MetricsInterval)
		})
	})

	t.Run("no auth", func(t *testing.T) {
		assert.Panics(t, func() {
			client := NewRedis(&Config{
				Endpoint:   globalConfig.Endpoint,
				PoolConfig: &PoolConfig{},
			})
			assert.Nil(t, client)
		})
	})

	t.Run("normal", func(t *testing.T) {
		client := NewRedis(&globalConfig)
		assert.NotNil(t, client)
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()
	})

	t.Run("invalid endpoint", func(t *testing.T) {
		assert.Panics(t, func() {
			client := NewRedis(&Config{
				Endpoint: &EndpointConfig{
					Address: globalConfig.Endpoint.Address,
					Port:    1234,
				},
				Auth:       globalConfig.Auth,
				PoolConfig: &PoolConfig{},
			})
			assert.Nil(t, client)
		})
	})

	t.Run("invalid auth", func(t *testing.T) {
		assert.Panics(t, func() {
			client := NewRedis(&Config{
				Endpoint:   globalConfig.Endpoint,
				Auth:       "1234",
				PoolConfig: &PoolConfig{},
			})
			assert.Nil(t, client)
		})
	})

	t.Run("invalid db", func(t *testing.T) {
		assert.Panics(t, func() {
			client := NewRedis(&Config{
				Endpoint:   globalConfig.Endpoint,
				Auth:       globalConfig.Auth,
				DB:         math.MaxInt16,
				PoolConfig: &PoolConfig{},
			})
			assert.Nil(t, client)
		})
	})

	t.Run("borrow check", func(t *testing.T) {
		client := NewRedis(&Config{
			Endpoint: globalConfig.Endpoint,
			Auth:     globalConfig.Auth,
			DB:       globalConfig.DB,
			PoolConfig: &PoolConfig{
				Active:         globalConfig.Active,
				Idle:           globalConfig.Idle,
				IdleTimeout:    globalConfig.IdleTimeout,
				WaitTimeout:    globalConfig.WaitTimeout,
				ReadTimeout:    globalConfig.ReadTimeout,
				WriteTimeout:   globalConfig.WriteTimeout,
				ConnectTimeout: globalConfig.ConnectTimeout,
			},
		})
		assert.NotNil(t, client)
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		for i := 0; i < 5; i++ {
			c := client.Conn()
			err := c.Close()
			assert.NoError(t, err)
		}
		s := client.PoolStats()
		assert.Equal(t, uint32(1), s.TotalConns)
		assert.Equal(t, uint32(1), s.IdleConns)

		time.Sleep(time.Second * 5)

		for i := 0; i < 5; i++ {
			c := client.Conn()
			err := c.Close()
			assert.NoError(t, err)
		}
		s = client.PoolStats()
		assert.Equal(t, uint32(1), s.TotalConns)
		assert.Equal(t, uint32(1), s.IdleConns)

		time.Sleep(time.Second * 5)

		// 断网
		_ = toxiProxy.Disable()
		defer func() {
			_ = toxiProxy.Enable()
		}()
		for i := 0; i < 5; i++ {
			c := client.Conn()
			err := c.Close()
			assert.NoError(t, err)
		}
		s = client.PoolStats()
		assert.Equal(t, uint32(1), s.TotalConns)
		assert.Equal(t, uint32(1), s.IdleConns)
	})

	t.Run("metrics", func(t *testing.T) {
		client := NewRedis(&Config{
			Endpoint:        globalConfig.Endpoint,
			Auth:            globalConfig.Auth,
			DB:              globalConfig.DB,
			MetricsInterval: ctime.Duration(time.Millisecond * 100),
			PoolConfig:      globalConfig.PoolConfig,
		})
		assert.NotNil(t, client)
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		for i := 0; i < 5; i++ {
			c := client.Conn()
			err := c.Close()
			assert.NoError(t, err)
			time.Sleep(time.Millisecond * 100)
		}

		time.Sleep(time.Second * 5)

		// 断网
		_ = toxiProxy.Disable()
		defer func() {
			_ = toxiProxy.Enable()
		}()
		for i := 0; i < 5; i++ {
			c := client.Conn()
			err := c.Close()
			assert.NoError(t, err)
			time.Sleep(time.Millisecond * 100)
		}
	})
}
