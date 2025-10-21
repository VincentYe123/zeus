package tracing

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"

	"github.com/stretchr/testify/assert"
)

var globalConfig Config

func TestMain(m *testing.M) {
	unitConfig := test.DecodeUnitConfigFromLocal(filepath.Join("..", "..", "..", test.UnitConfigPath))
	globalConfig = Config{
		AppName: "z-boot-test",
		Sampler: &SamplerConfig{
			Param: 1,
		},
		Reporter: &ReporterConfig{
			CollectorEndpoint: unitConfig.Trace.CollectorEndpoint,
		},
		Config: &render.Config{
			Stdout: true,
		},
	}

	code := m.Run()

	test.CloseUnitProxy()

	os.Exit(code)
}

type testCase struct {
	Name string
	Func func(c *testCase, t *testing.T) (assertFunc func(t *testing.T))

	assertFunc func(t *testing.T)
}

func TestNew(t *testing.T) {
	t.Run("invalid config", func(t *testing.T) {
		assert.Panics(t, func() {
			New(nil)
		})

		assert.Panics(t, func() {
			New(&Config{
				Reporter: &ReporterConfig{
					CollectorEndpoint: "invalid",
				},
			})
		})
	})

	t.Run("default config", func(t *testing.T) {
		New(&Config{
			AppName:  globalConfig.AppName,
			Sampler:  globalConfig.Sampler,
			Reporter: globalConfig.Reporter,
			Config:   nil,
		})
		defer Close()

		assert.NotNil(t, _tracer.conf.Config)
		assert.Equal(t, _infoFile, _tracer.conf.Config.OutFile)
		assert.Equal(t, defaultPattern, _tracer.conf.Config.StdoutPattern)
		assert.Equal(t, defaultPattern, _tracer.conf.Config.OutPattern)
		assert.NotNil(t, _tracer.conf.Span)
		assert.Equal(t, DefaultSampleComponentTypes, _tracer.conf.Span.SampleComponentTypes)
	})

	t.Run("verbose span config", func(t *testing.T) {
		New(&Config{
			AppName:  globalConfig.AppName,
			Sampler:  globalConfig.Sampler,
			Reporter: globalConfig.Reporter,
			Span: &SpanConfig{
				Verbose: true,
			},
		})
		defer Close()

		assert.Equal(t, VerboseSampleComponentTypes, _tracer.conf.Span.SampleComponentTypes)
	})

	t.Run("invalid close", func(t *testing.T) {
		assert.Panics(t, func() {
			Close()
		})
	})

	t.Run("normal", func(t *testing.T) {
		cases := make([]*testCase, 0)
		cases = append(cases, middlewareTest...)

		for _, c := range cases {
			current := c
			t.Run(fmt.Sprintf("%s-run", current.Name), func(t *testing.T) {
				assertFunc := current.Func(current, t)
				current.assertFunc = assertFunc
			})
		}

		time.Sleep(time.Second * 30)

		for _, c := range cases {
			current := c
			t.Run(fmt.Sprintf("%s-assert", current.Name), func(t *testing.T) {
				current.assertFunc(t)
			})
			time.Sleep(time.Millisecond * 100)
		}
	})
}

func TestGetCurrentSpanFromContext(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		New(&globalConfig)
		defer Close()

		ctx := context.Background()
		ctx, _ = _tracer.Span(ctx, "something")

		_, err := GetCurrentSpanFromContext(ctx)
		assert.NoError(t, err)
	})

	t.Run("nil", func(t *testing.T) {
		New(&globalConfig)
		defer Close()

		_, err := GetCurrentSpanFromContext(context.Background())
		assert.Error(t, err)
		assert.Equal(t, "context value is null or not span", err.Error())
	})
}
