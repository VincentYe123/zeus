package mongo

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gitlab.qomolo.com/changqing.ye/zeus/internal"
	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

var pingCases = []test.SyncUnitCase{
	{
		Name: "normal",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "mongdb normal")

			c := NewMongo(&globalConfig)
			defer func(c2 *DB, c context.Context) {
				_ = c2.Close(c)
			}(c, ctx)

			err := c.Ping(ctx)
			assert.NoError(t, err)
		},
	},
	{
		Name: "disconnect write",
		Func: func(t *testing.T) {
			// 断网
			for _, proxy := range toxiProxies {
				_ = proxy.Disable()
			}
			time.Sleep(time.Second)
			defer func() {
				for _, proxy := range toxiProxies {
					_ = proxy.Enable()
				}
				time.Sleep(time.Second)
			}()

			// mongo会在初始化时从服务端拉取真实的地址
			// 故无法通过中断代理来达到建连失败
			assert.Panics(t, func() {
				_ = NewMongo(&globalConfig)
			})
		},
	},
	{
		Name: "disconnect read",
		Func: func(t *testing.T) {
			// 断网
			for _, proxy := range toxiReadProxies {
				_ = proxy.Disable()
			}
			time.Sleep(time.Second)
			defer func() {
				for _, proxy := range toxiReadProxies {
					_ = proxy.Enable()
				}
				time.Sleep(time.Second)
			}()

			// mongo会在初始化时从服务端拉取真实的地址
			// 故无法通过中断代理来达到建连失败
			assert.Panics(t, func() {
				_ = NewMongo(&globalConfig)
			})
		},
	},
}

var simpleCases = []test.SyncUnitCase{
	{
		"Connection",
		func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "mongdb normal")

			c := NewMongo(&globalConfig)
			defer func(c2 *DB, c context.Context) {
				_ = c2.Close(c)
			}(c, ctx)

			t.Run("write", func(t *testing.T) {
				con := c.Connection()
				assert.Equal(t, c.write, con)
			})

			t.Run("read", func(t *testing.T) {
				con := c.ReadOnlyConnection()
				assert.Equal(t, c.read[0], con)
			})
		},
	},
	{
		Name: "Collection",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "mongdb normal")

			c := NewMongo(&globalConfig)
			defer func(c2 *DB, c context.Context) {
				_ = c2.Close(c)
			}(c, ctx)

			t.Run("write", func(t *testing.T) {
				collection := c.Collection("user")
				// assert.Equal(t, c.write, collection)
				assert.Equal(t, "user", collection.Name())
				assert.Equal(t, c.GetConfig().DSN.DBName, collection.Database().Name())
			})

			t.Run("read", func(t *testing.T) {
				collection := c.ReadOnlyCollection("user")
				// assert.Equal(t, c.read[0], collection)
				assert.Equal(t, "user", collection.Name())
				assert.Equal(t, c.GetConfig().ReadDSN[0].DBName, collection.Database().Name())
			})

			t.Run("primary", func(t *testing.T) {
				collection := c.PrimaryCollection("user")
				// assert.Equal(t, c.write, collection)
				assert.Equal(t, "user", collection.Name())
			})
		},
	},
}

func TestDB(t *testing.T) {
	t.Run("Ping", func(t *testing.T) {
		test.RunSyncCases(t, pingCases...)
	})

	t.Run("simple method", func(t *testing.T) {
		test.RunSyncCases(t, simpleCases...)
	})
}
