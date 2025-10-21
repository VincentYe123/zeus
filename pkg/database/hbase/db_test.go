package hbase

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tsuna/gohbase/hrpc"
	"gitlab.qomolo.com/changqing.ye/zeus/internal"
	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

var (
	globalConfig      Config
	globalTraceConfig tracing.Config
)

func TestMain(m *testing.M) {
	var unitConfig *test.UnitConfig
	_, unitConfig = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"database.hbase",
	)

	globalConfig = Config{
		Endpoint: []string{
			fmt.Sprintf("%s:%d", unitConfig.Hbase.Address, unitConfig.Hbase.Port),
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

func TestNewHbase(t *testing.T) {
	t.Run("invalid config", func(t *testing.T) {
		assert.Panics(t, func() {
			_ = NewHbase(nil)
		})

		assert.Panics(t, func() {
			_ = NewHbase(&Config{
				Endpoint: nil,
			})
		})
	})

	t.Run("default config", func(t *testing.T) {
		assert.NotPanics(t, func() {
			client := NewHbase(&Config{
				Endpoint: globalConfig.Endpoint,
			})
			c := client.conf

			assert.NotNil(t, c.Config)
			assert.Equal(t, defaultPattern, c.Config.StdoutPattern)
			assert.Equal(t, defaultPattern, c.Config.OutPattern)
			assert.Equal(t, _infoFile, c.Config.OutFile)
		})
	})

	t.Run("normal", func(t *testing.T) {
		client := NewHbase(&globalConfig)
		assert.NotNil(t, client)
		defer func() {
			_ = client.Close()
		}()
	})

	t.Run("admin", func(t *testing.T) {
		globalConfig.EnableAdminClient = true
		client := NewHbase(&globalConfig)
		assert.NotNil(t, client)
		defer func() {
			_ = client.Close()
		}()
	})
}

func TestDB_Put(t *testing.T) {
	t.Run("put", func(t *testing.T) {
		db := NewHbase(&globalConfig)
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}

		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "hbase put")
		values := map[string]map[string][]byte{"cf": {"test": []byte("test")}}
		putRequest, err := hrpc.NewPutStr(ctx, "test", "zeus", values)
		assert.Nil(t, err)

		_, err = db.Put(putRequest)
		assert.Nil(t, err)
	})
}

func TestDB_Get(t *testing.T) {
	t.Run("get", func(t *testing.T) {
		db := NewHbase(&globalConfig)
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}

		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "hbase get")
		getRequest, err := hrpc.NewGetStr(ctx, "test", "zeus")
		assert.Nil(t, err)

		got, err := db.Get(getRequest)
		assert.Nil(t, err)
		assert.NotNil(t, got.Cells)
	})
}

func TestDB_Delete(t *testing.T) {
	t.Run("delete", func(t *testing.T) {
		db := NewHbase(&globalConfig)
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}

		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "hbase delete")
		values := map[string]map[string][]byte{"cf": {"test": []byte("test")}}
		delRequest, err := hrpc.NewDelStr(ctx, "test", "zeus", values)
		assert.Nil(t, err)

		_, err = db.Delete(delRequest)
		assert.Nil(t, err)
	})
}

func TestDB_Increment(t *testing.T) {
	t.Run("increment", func(t *testing.T) {
		db := NewHbase(&globalConfig)
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}

		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "hbase increment")
		values := map[string]map[string][]byte{"cf": {"test": []byte("100")}}
		incrRequest, err := hrpc.NewIncStr(ctx, "test", "zeus", values)
		assert.Nil(t, err)

		_, err = db.Increment(incrRequest)
		assert.NotNil(t, err)
	})
}

func TestDB_Append(t *testing.T) {
	t.Run("append", func(t *testing.T) {
		db := NewHbase(&globalConfig)
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}

		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "hbase append")
		values := map[string]map[string][]byte{"cf": {"test": []byte("100")}}
		appRequest, err := hrpc.NewAppStr(ctx, "test", "zeus", values)
		assert.Nil(t, err)

		_, err = db.Append(appRequest)
		assert.Nil(t, err)
	})
}

func TestDB_CheckAndPut(t *testing.T) {
	t.Run("checkAndPut", func(t *testing.T) {
		db := NewHbase(&globalConfig)
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "hbase checkAndPut")
		values := map[string]map[string][]byte{"cf": {"test": []byte("200")}}
		put, err := hrpc.NewPutStr(ctx, "test", "zeus", values)
		assert.Nil(t, err)

		res, err := db.CheckAndPut(put, "cf", "test", []byte("100"))
		assert.Nil(t, err)
		assert.Equal(t, true, res)
	})
}

func TestDB_Scan(t *testing.T) {
	t.Run("scan", func(t *testing.T) {
		db := NewHbase(&globalConfig)
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}

		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "hbase scan")
		scanRequest, err := hrpc.NewScanStr(ctx, "test")
		assert.Nil(t, err)

		scanner := db.Scan(scanRequest)
		for {
			_, err := scanner.Next()
			if err == io.EOF {
				break
			}

			assert.Nil(t, err)
		}
	})
}

func TestDB_SendBatch(t *testing.T) {
	t.Run("SendBatch", func(t *testing.T) {
		db := NewHbase(&globalConfig)
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "hbase sendBatch")
		values := map[string]map[string][]byte{"cf": {"test": []byte("200")}}
		call, err := hrpc.NewDelStr(ctx, "test", "zeus", values)
		assert.Nil(t, err)

		_, allOk := db.SendBatch(ctx, []hrpc.Call{call})
		assert.Equal(t, true, allOk)
	})
}
