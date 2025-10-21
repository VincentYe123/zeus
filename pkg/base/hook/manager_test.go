package hook

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gitlab.qomolo.com/changqing.ye/zeus/internal"
	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/sentry"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
	oteltrace "go.opentelemetry.io/otel/trace"
)

func TestManager_RegisterLogHook(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		st := time.Now()
		et := time.Now().Add(time.Hour)
		hk := NewManager().
			RegisterLogHook(&render.Config{
				Stdout:        true,
				StdoutPattern: "%S - %E",
			}, map[string]render.PatternFunc{
				"S": render.PatternStartTime,
				"E": render.PatternEndTime,
			}).
			CreateHook(context.Background()).
			AddArg(render.StartTimeArgKey, st).
			AddArg(render.EndTimeArgKey, et)

		hk.ProcessPreHook()
		hk.ProcessAfterHook()
	})

	t.Run("duplicate", func(t *testing.T) {
		hkm := NewManager().
			RegisterLogHook(&render.Config{
				Stdout:        true,
				StdoutPattern: "%S - %E",
			}, map[string]render.PatternFunc{
				"S": render.PatternStartTime,
				"E": render.PatternEndTime,
			})

		assert.Panics(t, func() {
			hkm.RegisterLogHook(&render.Config{
				Stdout:        true,
				StdoutPattern: "%S - %E",
			}, map[string]render.PatternFunc{
				"S": render.PatternStartTime,
				"E": render.PatternEndTime,
			})
		})
	})
}

func TestManager_AddArg(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		st := time.Now()
		hk := NewManager().
			CreateHook(context.Background()).
			AddArg(render.StartTimeArgKey, st)

		assert.Equal(t, st, hk.Arg(render.StartTimeArgKey).(time.Time))
	})
}

func BenchmarkManager_AddArg(b *testing.B) {
	b.Run("safe", func(b *testing.B) {
		st := time.Now()
		hkm := NewManager()

		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				hkm.AddArg(render.StartTimeArgKey, st).
					CreateHook(context.Background())
			}
		})
	})
}

func TestManager_RegisterHook(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		st := time.Now()
		et := time.Now().Add(time.Hour)
		var sts, ets string

		hk := NewManager().
			RegisterHook(func(hk *Hook) {
				sts = render.PatternStartTime(hk.args).StringValue()
			}, func(hk *Hook) {
				ets = render.PatternEndTime(hk.args).StringValue()
			}).
			CreateHook(context.Background()).
			AddArg(render.StartTimeArgKey, st).
			AddArg(render.EndTimeArgKey, et)

		hk.ProcessPreHook()
		assert.Equal(t, st.Format(ctime.FormatLayoutDefaultMillisecond), sts)
		assert.NotEqual(t, et.Format(ctime.FormatLayoutDefaultMillisecond), ets)

		hk.ProcessAfterHook()
		assert.Equal(t, et.Format(ctime.FormatLayoutDefaultMillisecond), ets)
	})
}

func BenchmarkManager_RegisterHook(b *testing.B) {
	b.Run("safe", func(b *testing.B) {
		st := time.Now()
		et := time.Now().Add(time.Hour)
		hkm := NewManager().
			AddArg(render.StartTimeArgKey, st).
			AddArg(render.EndTimeArgKey, et)

		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				hkm.RegisterHook(func(hk *Hook) {
					render.PatternStartTime(hk.args).StringValue()
				}, func(hk *Hook) {
					render.PatternEndTime(hk.args).StringValue()
				}).
					CreateHook(context.Background())
			}
		})
	})
}

func TestManager_CreateHook(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		NewManager().CreateHook(context.Background())
	})

	t.Run("same args", func(t *testing.T) {
		m := make(map[string]interface{})
		for i := 0; i < 10; i++ {
			m[strconv.Itoa(i)] = fmt.Sprintf("this is %d", i)
		}

		hkm := NewManager()
		for k, v := range m {
			hkm.AddArg(k, v)
		}
		args := hkm.CreateHook(context.Background()).Args()

		for k, v := range m {
			arg, ok := args[k]
			assert.Equal(t, true, ok)
			assert.Equal(t, v, arg)
		}
	})
}

func TestManager_RegisterTracingHook(t *testing.T) {
	unitConfig := test.DecodeUnitConfigFromLocal(filepath.Join("..", "..", "..", test.UnitConfigPath))
	tracing.New(&tracing.Config{
		Reporter: &tracing.ReporterConfig{CollectorEndpoint: unitConfig.Trace.CollectorEndpoint},
		Span: &tracing.SpanConfig{
			SampleComponentTypes: tracing.TestSampleComponentTypes,
		},
	})

	t.Run("normal", func(t *testing.T) {
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "unittest")
		step := 0

		hk := NewManager().
			RegisterTracingHook(func(hk *Hook) (string, tracing.ComponentType) {
				return "unit-RegisterTracingHook-normal", tracing.ComponentTypeTest
			}, func(hk *Hook, span oteltrace.Span) {
				step++
			}, func(hk *Hook, span oteltrace.Span) {
				step++
			}).
			CreateHook(ctx)

		hk.ProcessPreHook()
		hk.ProcessAfterHook()
		assert.Equal(t, 2, step)
	})

	t.Run("invalid name", func(t *testing.T) {
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "unittest")
		step := 0

		hk := NewManager().
			RegisterTracingHook(func(hk *Hook) (string, tracing.ComponentType) {
				return "", tracing.ComponentTypeTest
			}, func(hk *Hook, span oteltrace.Span) {
				step++
			}, func(hk *Hook, span oteltrace.Span) {
				step++
			}).
			CreateHook(ctx)

		hk.ProcessPreHook()
		hk.ProcessAfterHook()
		assert.Equal(t, 0, step)
	})

	t.Run("error span", func(t *testing.T) {
		step := 0

		hk := NewManager().
			RegisterTracingHook(func(hk *Hook) (string, tracing.ComponentType) {
				return "unit-RegisterTracingHook-normal", tracing.ComponentTypeTest
			}, func(hk *Hook, span oteltrace.Span) {
				step++
			}, func(hk *Hook, span oteltrace.Span) {
				step++
			}).
			CreateHook(context.Background())

		hk.ProcessPreHook()
		hk.ProcessAfterHook()
		assert.Equal(t, 0, step)
	})

	t.Run("unsupport type", func(t *testing.T) {
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "unittest")
		step := 0

		hk := NewManager().
			RegisterTracingHook(func(hk *Hook) (string, tracing.ComponentType) {
				return "unit-RegisterTracingHook-normal", tracing.ComponentType(time.Now().String())
			}, func(hk *Hook, span oteltrace.Span) {
				step++
			}, func(hk *Hook, span oteltrace.Span) {
				step++
			}).
			CreateHook(ctx)

		hk.ProcessPreHook()
		hk.ProcessAfterHook()
		assert.Equal(t, 0, step)
	})
}

func TestManager_RegisterSentryBreadCrumbHook(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		step := 0

		hk := NewManager().
			RegisterSentryBreadCrumbHook(func(hk *Hook) *sentry.Breadcrumb {
				step++
				return &sentry.Breadcrumb{
					Category: "unittest",
					Data:     render.NewPatternResultMap(),
				}
			}).
			CreateHook(context.Background())

		hk.ProcessPreHook()
		hk.ProcessAfterHook()
		assert.Equal(t, 1, step)
	})
}

func TestManager_GetLogger(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		hkm := NewManager().
			RegisterLogHook(&render.Config{
				Stdout:        true,
				StdoutPattern: "%S - %E",
			}, map[string]render.PatternFunc{
				"S": render.PatternStartTime,
				"E": render.PatternEndTime,
			})

		logger := hkm.GetLogger()
		assert.NotNil(t, logger)
	})
}

func TestManager_Close(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		hkm := NewManager().
			RegisterLogHook(&render.Config{
				Stdout:        true,
				StdoutPattern: "%S - %E",
			}, map[string]render.PatternFunc{
				"S": render.PatternStartTime,
				"E": render.PatternEndTime,
			})

		assert.NotPanics(t, func() {
			hkm.Close()
		})
	})
}
