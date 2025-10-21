package amqp

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	toxiproxy "github.com/Shopify/toxiproxy/client"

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
		"queue",
	)

	globalConfig = Config{
		Endpoint: &EndpointConfig{
			Address: unitConfig.Queue.Address,
			Port:    unitConfig.Queue.Port,
		},
		UserName:       unitConfig.Queue.UserName,
		Password:       unitConfig.Queue.Password,
		VHost:          unitConfig.Queue.VHost,
		ConnectTimeout: ctime.Duration(time.Second * 10),
		ReconnectDelay: ctime.Duration(time.Second * 5),
		ReInitDelay:    ctime.Duration(time.Second * 5),
		Session: map[string]*SessionConfig{
			"unit": {
				QueueName:      "unittest",
				ExchangeName:   "boot",
				RoutingKey:     "",
				Durable:        true,
				AutoDelete:     false,
				Exclusive:      false,
				NoWait:         false,
				ConnectTimeout: ctime.Duration(time.Second * 15),
				ReconnectDelay: ctime.Duration(time.Second * 3),
				ReInitDelay:    ctime.Duration(time.Second * 3),
			},
		},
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
