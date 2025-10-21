package redlock

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	toxiproxy "github.com/Shopify/toxiproxy/client"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/database/redis"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

var (
	globalConfig Config
	pool         *redis.Rdb
	toxiProxy    *toxiproxy.Proxy

	globalTraceConfig tracing.Config
)

func TestMain(m *testing.M) {
	var unitConfig *test.UnitConfig
	toxiProxy, unitConfig = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"net.redlock",
	)

	pool = redis.NewRedis(&redis.Config{
		PoolConfig: &redis.PoolConfig{
			Active:      50,
			Idle:        20,
			IdleTimeout: ctime.Duration(time.Hour * 2),
		},
		MetricsInterval: ctime.Duration(time.Second),
		DB:              unitConfig.Redlock.DB,
		Endpoint: &redis.EndpointConfig{
			Address: unitConfig.Redlock.Address,
			Port:    unitConfig.Redlock.Port,
		},
		Auth: unitConfig.Redlock.Auth,
		Config: &render.Config{
			Stdout: true,
		},
	})

	globalConfig = Config{
		ExpiryTime:  ctime.Duration(10 * time.Second),
		Tries:       50,
		RetryDelay:  ctime.Duration(50 * time.Millisecond),
		DriftFactor: 0.01,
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
