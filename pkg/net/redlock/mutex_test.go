package redlock

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gitlab.qomolo.com/changqing.ye/zeus/internal"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

func TestMutex_Lock(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := New(&globalConfig, pool)
		m := client.NewMutex(fmt.Sprintf("lock-normal-%d", time.Now().Nanosecond()))
		assert.NotNil(t, m)

		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "redlock normal")

		err := m.Lock(ctx)
		assert.NoError(t, err)
		defer func() {
			m.Unlock(ctx)
		}()

		err = m.Lock(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "lock already taken")

		result := m.Unlock(ctx)
		assert.True(t, result)

		err = m.Lock(ctx)
		assert.NoError(t, err)
	})

	t.Run("expire", func(t *testing.T) {
		client := New(&globalConfig, pool)
		m := client.NewMutex(fmt.Sprintf("lock-expire-%d", time.Now().Nanosecond()))
		assert.NotNil(t, m)

		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "redlock normal")

		err := m.Lock(ctx)
		assert.NoError(t, err)
		defer func() {
			m.Unlock(ctx)
		}()

		err = m.Lock(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "lock already taken")

		time.Sleep(time.Duration(globalConfig.ExpiryTime))

		err = m.Lock(ctx)
		assert.NoError(t, err)
	})

	t.Run("retry", func(t *testing.T) {
		tries := 10
		retryDelay := 100 * time.Millisecond
		retryTotal := time.Duration(tries-1) * retryDelay
		expiryTime := 5 * time.Second
		client := New(&Config{
			ExpiryTime:  ctime.Duration(expiryTime),
			Tries:       tries,
			RetryDelay:  ctime.Duration(retryDelay),
			DriftFactor: 0.01,
			Config: &render.Config{
				Stdout: true,
			},
		}, pool)
		m := client.NewMutex(fmt.Sprintf("lock-retry-%d", time.Now().Nanosecond()))
		assert.NotNil(t, m)

		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "redlock normal")

		err := m.Lock(ctx)
		assert.NoError(t, err)
		defer func() {
			m.Unlock(ctx)
		}()

		// 消耗1个retryTotal时间
		st := time.Now()
		err = m.Lock(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "lock already taken")
		et := time.Now()
		assert.Greater(t, et.Sub(st).Nanoseconds(), retryTotal.Nanoseconds())

		// sleep结束后，剩余0.5个retryTotal时间
		time.Sleep(expiryTime - retryTotal*3/2)

		// 重试一半次数时会成功
		err = m.Lock(ctx)
		assert.NoError(t, err)
	})

	t.Run("disconnect", func(t *testing.T) {
		client := New(&globalConfig, pool)
		m := client.NewMutex(fmt.Sprintf("lock-disconnect-%d", time.Now().Nanosecond()))
		assert.NotNil(t, m)

		_ = toxiProxy.Disable()
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "redlock normal")

		err := m.Lock(ctx)
		assert.Error(t, err)

		go func() {
			time.Sleep(time.Duration(globalConfig.RetryDelay))
			_ = toxiProxy.Enable()
		}()
		err = m.Lock(ctx)
		assert.NoError(t, err)
		defer func() {
			m.Unlock(ctx)
		}()
	})
}

func TestMutex_Unlock(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := New(&globalConfig, pool)
		m := client.NewMutex(fmt.Sprintf("unlock-normal-%d", time.Now().Nanosecond()))
		assert.NotNil(t, m)

		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "redlock normal")

		result := m.Unlock(ctx)
		assert.False(t, result)

		err := m.Lock(ctx)
		assert.NoError(t, err)
		defer func() {
			m.Unlock(ctx)
		}()

		result = m.Unlock(ctx)
		assert.True(t, result)

		result = m.Unlock(ctx)
		assert.False(t, result)
	})
}

func TestMutex_Extend(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		tries := 10
		retryDelay := 100 * time.Millisecond
		retryTotal := time.Duration(tries-1) * retryDelay
		expiryTime := 5 * time.Second
		client := New(&Config{
			ExpiryTime:  ctime.Duration(expiryTime),
			Tries:       tries,
			RetryDelay:  ctime.Duration(retryDelay),
			DriftFactor: 0.01,
			Config: &render.Config{
				Stdout: true,
			},
		}, pool)
		m := client.NewMutex(fmt.Sprintf("extend-normal-%d", time.Now().Nanosecond()))
		assert.NotNil(t, m)

		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "redlock normal")

		err := m.Lock(ctx)
		assert.NoError(t, err)
		defer func() {
			m.Unlock(ctx)
		}()

		// 消耗1个retryTotal时间
		err = m.Lock(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "lock already taken")

		// 重置
		result := m.Extend(ctx)
		assert.True(t, result)

		// sleep后，剩余2个retryTotal时间
		time.Sleep(expiryTime - retryTotal*2)

		// 消耗1个retryTotal时间
		err = m.Lock(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "lock already taken")

		err = m.Lock(ctx)
		assert.NoError(t, err)
	})

	t.Run("fail", func(t *testing.T) {
		expiryTime := 5 * time.Second
		client := New(&Config{
			ExpiryTime:  ctime.Duration(expiryTime),
			Tries:       10,
			RetryDelay:  ctime.Duration(100 * time.Millisecond),
			DriftFactor: 0.01,
			Config: &render.Config{
				Stdout: true,
			},
		}, pool)
		m := client.NewMutex(fmt.Sprintf("extend-fail-%d", time.Now().Nanosecond()))
		assert.NotNil(t, m)

		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "redlock normal")

		err := m.Lock(ctx)
		assert.NoError(t, err)
		defer func() {
			m.Unlock(ctx)
		}()

		err = m.Lock(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "lock already taken")

		time.Sleep(expiryTime)

		result := m.Extend(ctx)
		assert.False(t, result)
	})
}
