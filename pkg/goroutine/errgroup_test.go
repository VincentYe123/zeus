package goroutine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/stretchr/testify/assert"
	"gitlab.qomolo.com/changqing.ye/zeus/internal"
	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

var globalTraceConfig tracing.Config

func TestMain(m *testing.M) {
	Init(&Config{
		Config: &render.Config{
			Stdout:        true,
			StdoutPattern: "[%T] [%t] [%U] [status: %a] [mode: %m] %S  Group: %N:%I , Current: %n:%i, %X",
		},
	})

	// 链路追踪单测
	unitConfig := test.DecodeUnitConfigFromLocal(filepath.Join("..", "..", test.UnitConfigPath))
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
	_ = Close()
	os.Exit(code)
}

func TestErrGroup_Wait(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "goroutine normal")

		eg := WithContext(ctx, "Test")

		eg.Go(ctx, "Test1", func(c context.Context) error {
			time.Sleep(2 * time.Second)

			return nil
		})
		eg.Go(ctx, "Test2", func(c context.Context) error {
			time.Sleep(1 * time.Second)

			return errors.New("this is a error")
		})

		err := eg.Wait()

		assert.NotNil(t, err)
	})
}

func TestErrGroup_Go(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "goroutine normal")

		eg := New("Test")

		eg.Go(ctx, "Test1", func(c context.Context) error {
			time.Sleep(1 * time.Second)

			return nil
		})
		eg.Go(ctx, "Test2", func(c context.Context) error {
			time.Sleep(2 * time.Second)

			return errors.New("this is a error")
		})

		err := eg.Wait()

		assert.NotNil(t, err)
	})

	t.Run("with context", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "goroutine normal")

		eg := WithContext(ctx, "Test")

		eg.Go(ctx, "Test1", func(c context.Context) error {
			time.Sleep(1 * time.Second)

			return nil
		})
		eg.Go(ctx, "Test2", func(c context.Context) error {
			time.Sleep(2 * time.Second)

			return errors.New("this is a error")
		})

		err := eg.Wait()

		assert.NotNil(t, err)
	})

	t.Run("panic", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "goroutine normal")

		eg := WithContext(ctx, "Test")

		eg.Go(ctx, "Test1", func(c context.Context) error {
			time.Sleep(1 * time.Second)

			panic(errors.New("this is panic"))
		})
		eg.Go(ctx, "Test2", func(c context.Context) error {
			time.Sleep(2 * time.Second)

			return nil
		})

		err := eg.Wait()

		assert.NotNil(t, err)
	})

	t.Run("duplicate", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "goroutine normal")

		eg := WithContext(ctx, "Test")

		eg.Go(ctx, "Test1", func(c context.Context) error {
			time.Sleep(1 * time.Second)

			return nil
		})
		eg.Go(ctx, "Test1", func(c context.Context) error {
			time.Sleep(2 * time.Second)

			return errors.New("this is a error")
		})

		err := eg.Wait()

		assert.Nil(t, err)
	})

	t.Run("duplicate-error", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "goroutine normal")

		eg := New("Test")

		eg.Go(ctx, "Test1", func(c context.Context) error {
			time.Sleep(1 * time.Second)

			return errors.New("this is a error")
		})
		time.Sleep(time.Second * 2)
		eg.Go(ctx, "Test1", func(c context.Context) error {
			return nil
		})

		err := eg.Wait()
		assert.Error(t, err)
	})

	t.Run("nil context", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "goroutine normal")

		eg := New("Test")

		eg.Go(nil, "Test1", func(c context.Context) error {
			time.Sleep(1 * time.Second)

			return nil
		})
		eg.Go(ctx, "Test2", func(c context.Context) error {
			time.Sleep(2 * time.Second)

			return nil
		})

		err := eg.Wait()
		assert.NoError(t, err)
	})
}

func TestErrGroup_GetGoroutineInfo(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "goroutine normal")

		eg := WithContext(ctx, "Test")

		eg.Go(ctx, "Test1", func(c context.Context) error {
			time.Sleep(1 * time.Second)

			return nil
		})
		eg.Go(ctx, "Test2", func(c context.Context) error {
			time.Sleep(2 * time.Second)

			return errors.New("this is a error")
		})

		e := eg.Wait()

		info, err := eg.GetGoroutineInfo("Test2")
		assert.Nil(t, err)
		assert.Equal(t, fmt.Sprintf("%s", e), fmt.Sprintf("%s", info.Error))
		assert.Equal(t, stateError, info.State)
		info, err = eg.GetGoroutineInfo("Test1")
		assert.Nil(t, err)
		assert.Nil(t, info.Error)
		_, err = eg.GetGoroutineInfo("Test3")
		assert.NotNil(t, err)
	})
}

func TestSetMaxWorker(t *testing.T) {
	t.Run("remain", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "goroutine normal")

		eg := New("Test", SetCancelMode(ctx), SetMaxWorker(2, false))

		eg.Go(ctx, "Test1", func(c context.Context) error {
			time.Sleep(1 * time.Second)

			return nil
		})

		err := eg.Wait()
		assert.Nil(t, err)
	})

	t.Run("full wait", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "goroutine normal")

		eg := New("Test", SetCancelMode(ctx), SetMaxWorker(2, true))

		eg.Go(ctx, "Test1", func(c context.Context) error {
			time.Sleep(1 * time.Second)

			return nil
		})
		eg.Go(ctx, "Test2", func(c context.Context) error {
			time.Sleep(500 * time.Millisecond)

			return nil
		})
		eg.Go(ctx, "Test3", func(c context.Context) error {
			time.Sleep(3 * time.Second)

			return nil
		})
		eg.Go(ctx, "Test4", func(c context.Context) error {
			time.Sleep(500 * time.Millisecond)

			return nil
		})
		eg.Go(ctx, "Test5", func(c context.Context) error {
			time.Sleep(100 * time.Millisecond)

			return nil
		})

		err := eg.Wait()
		assert.Nil(t, err)
	})

	t.Run("full not-wait", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "goroutine normal")

		eg := New("Test", SetCancelMode(ctx), SetMaxWorker(2, false))

		eg.Go(ctx, "Test1", func(c context.Context) error {
			time.Sleep(1 * time.Second)

			return nil
		})
		eg.Go(ctx, "Test2", func(c context.Context) error {
			time.Sleep(500 * time.Millisecond)

			return nil
		})
		eg.Go(ctx, "Test3", func(c context.Context) error {
			time.Sleep(1 * time.Second)

			return nil
		})
		eg.Go(ctx, "Test4", func(c context.Context) error {
			time.Sleep(500 * time.Millisecond)

			return nil
		})
		eg.Go(ctx, "Test5", func(c context.Context) error {
			time.Sleep(800 * time.Millisecond)

			return nil
		})

		err := eg.Wait()
		assert.NotNil(t, err)
	})
}

func BenchmarkSetMaxWorker(b *testing.B) {
	b.Run("check cpu", func(b *testing.B) {
		Init(&Config{
			Config: &render.Config{
				Stdout: false,
			},
		})

		ctx := context.Background()
		eg := New("Test", SetMaxWorker(10, true))

		beforePercent, err := cpu.Percent(time.Second, false)
		assert.Nil(b, err)
		b.StartTimer()

		var finishCount int64
		for i := 0; i < 1000; i++ {
			j := i
			go func() {
				eg.Go(ctx, strconv.Itoa(j), func(c context.Context) error {
					time.Sleep(100 * time.Millisecond)
					atomic.AddInt64(&finishCount, 1)
					return nil
				})
			}()
		}

		go func() {
			tck := time.NewTicker(time.Second)
			for {
				<-tck.C
				curPercent, e := cpu.Percent(time.Second, false)
				assert.Nil(b, e)
				fmt.Println(atomic.LoadInt64(&finishCount), curPercent[0], beforePercent[0])
				// 不可超过50%cpu
				assert.LessOrEqual(b, curPercent[0], beforePercent[0]+50)
			}
		}()

		err = eg.Wait()
		assert.Nil(b, err)
		b.StopTimer()

		afterPercent, err := cpu.Percent(time.Second, false)
		assert.Nil(b, err)
		fmt.Println(afterPercent[0], beforePercent[0])
		// 不可超过50%cpu
		assert.LessOrEqual(b, afterPercent[0], beforePercent[0]+50)
	})
}
