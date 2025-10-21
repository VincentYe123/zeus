package amqp

import (
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

var testNew = []test.SyncUnitCase{
	{
		Name: "empty config",
		Func: func(t *testing.T) {
			assert.Panics(t, func() {
				New(nil)
			})
		},
	},
	{
		Name: "default config",
		Func: func(t *testing.T) {
			q := New(&Config{})
			assert.NotNil(t, q)
			assert.NotNil(t, q.config)

			c := q.config
			assert.NotNil(t, c.Config)
			assert.Equal(t, defaultPattern, c.StdoutPattern)
			assert.Equal(t, defaultPattern, c.OutPattern)
			assert.Equal(t, _infoFile, c.OutFile)

			assert.Equal(t, DefaultConnectTimeout, time.Duration(c.ConnectTimeout))
			assert.Equal(t, DefaultReconnectDelay, time.Duration(c.ReconnectDelay))
			assert.Equal(t, DefaultReInitDelay, time.Duration(c.ReInitDelay))
		},
	},
}

var testQueueNewSession = []test.SyncUnitCase{
	{
		Name: "invalid session",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unknown")
			assert.Nil(t, s)
			if assert.Error(t, err) {
				assert.Equal(t, "session unknown haven't config", err.Error())
			}
		},
	},
	{
		Name: "default config",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			globalConfig.Session["default"] = &SessionConfig{
				QueueName:    "unittest",
				ExchangeName: "boot",
				RoutingKey:   "",
				Durable:      true,
			}
			q := New(&globalConfig)
			s, err := q.NewSession("default")
			assert.NoError(t, err)
			assert.NotNil(t, s)

			qc := q.config
			sc := s.config
			assert.Equal(t, qc.ConnectTimeout, sc.ConnectTimeout)
			assert.Equal(t, qc.ReconnectDelay, sc.ReconnectDelay)
			assert.Equal(t, qc.ReInitDelay, sc.ReInitDelay)
		},
	},
	{
		Name: "connectAMQPServer timeout",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			_ = toxiProxy.Disable()
			defer func() {
				_ = toxiProxy.Enable()
			}()

			q := New(&globalConfig)
			_, err := q.NewSession("unit")
			assert.EqualError(t, err, ErrNotConnected.Error())
		},
	},
	{
		Name: "reconnect",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)
			assert.NotNil(t, s)
			assert.Equal(t, true, s.IsReady())

			// 断网
			_ = toxiProxy.Disable()
			time.Sleep(time.Second)
			assert.Equal(t, false, s.IsReady())

			// 恢复网络
			_ = toxiProxy.Enable()
			time.Sleep(time.Second * 5)
			assert.Equal(t, true, s.IsReady())
		},
	},
	{
		Name: "re init before close",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			globalConfig.Session["reinit"] = &SessionConfig{
				QueueName:    "unittest",
				ExchangeName: "boot",
				RoutingKey:   "",
				Durable:      true,
				ReInitDelay:  ctime.Duration(time.Second * 15),
			}
			q := New(&globalConfig)
			s, err := q.NewSession("reinit")
			assert.NoError(t, err)

			// 断网
			_ = toxiProxy.Disable()
			time.Sleep(time.Second)
			assert.Equal(t, false, s.IsReady())

			// 恢复网络
			_ = toxiProxy.Enable()
			time.Sleep(time.Second * 3)
			assert.Equal(t, false, s.IsReady())
		},
	},
	{
		Name: "declare error",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			globalConfig.Session["DeclareError"] = &SessionConfig{
				QueueName:    "unittest",
				ExchangeName: "boot",
				RoutingKey:   "",
				Durable:      true,
				Args: amqp.Table{
					"some": uint(1),
				},
				ReInitDelay: ctime.Duration(time.Second),
			}
			q := New(&globalConfig)
			_, err := q.NewSession("DeclareError")
			assert.Equal(t, err, ErrNotConnected)
		},
	},
}

func TestNew(t *testing.T) {
	t.Run("New", func(t *testing.T) {
		test.RunSyncCases(t, testNew...)
	})

	t.Run("Queue_NewSession", func(t *testing.T) {
		test.RunSyncCases(t, testQueueNewSession...)
	})
}
