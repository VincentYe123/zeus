package gin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestFromGinContext(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx, _ := CreateGinTestContext(w)

		key := _context.NewKey(time.Now().String())
		value := time.Now().Nanosecond()
		ctx.Set(key, value)

		expectedCtx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		ctx.Request, _ = http.NewRequestWithContext(expectedCtx, "GET", "/", nil)

		assertFunc := func(ctx context.Context) {
			assert.Equal(t, value, ctx.Value(key))
			dt, ok := ctx.Deadline()
			assert.False(t, ok)
			assert.False(t, dt.After(time.Now()))
			select {
			case <-ctx.Done():
				assert.Error(t, ctx.Err())
				assert.Equal(t, context.DeadlineExceeded, ctx.Err())
			case now := <-time.NewTicker(time.Second * 2).C:
				assert.NotNil(t, now)
			}
		}
		assertFunc(ctx)
	})

	t.Run("gin default", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)

		key := time.Now().String()
		value := time.Now().Nanosecond()
		ctx.Set(key, value)

		expectedCtx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		ctx.Request, _ = http.NewRequestWithContext(expectedCtx, "GET", "/", nil)

		assertFunc := func(ctx context.Context) {
			assert.Equal(t, value, ctx.Value(key))
			dt, ok := ctx.Deadline()
			assert.False(t, ok)
			assert.Empty(t, dt)
			assert.NoError(t, ctx.Err())
			select {
			case d := <-ctx.Done():
				assert.Nil(t, d)
				assert.NoError(t, ctx.Err())
			case now := <-time.NewTicker(time.Second * 2).C:
				assert.NotNil(t, now)
			}
		}
		assertFunc(ctx)
	})

	t.Run("default", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx, _ := CreateGinTestContext(w)

		key := _context.NewKey(time.Now().String())
		value := time.Now().Nanosecond()
		ctx.Set(key, value)

		assertFunc := func(ctx context.Context) {
			assert.Equal(t, value, ctx.Value(key.ToString()))
			dt, ok := ctx.Deadline()
			assert.False(t, ok)
			assert.Empty(t, dt)
			assert.NoError(t, ctx.Err())
			select {
			case d := <-ctx.Done():
				assert.Nil(t, d)
				assert.NoError(t, ctx.Err())
			case now := <-time.NewTicker(time.Second * 2).C:
				assert.NotNil(t, now)
			}
		}
		assertFunc(ctx)
	})

	t.Run("value", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx, _ := CreateGinTestContext(w)
		var (
			key           _context.Key
			realValue     interface{}
			expectedValue interface{}
		)

		key = _context.NewKey("bool")
		expectedValue = true
		ctx.Set(key, expectedValue)
		realValue = ctx.GetBool(key)
		assert.Equal(t, expectedValue, realValue)
		realValue = ctx.MustGet(key)
		assert.Equal(t, expectedValue, realValue)

		key = _context.NewKey("string")
		expectedValue = "abc"
		ctx.Set(key, expectedValue)
		realValue = ctx.GetString(key)
		assert.Equal(t, expectedValue, realValue)

		key = _context.NewKey("int")
		expectedValue = 1
		ctx.Set(key, expectedValue)
		realValue = ctx.GetInt(key)
		assert.Equal(t, expectedValue, realValue)

		key = _context.NewKey("int64")
		expectedValue = int64(123)
		ctx.Set(key, expectedValue)
		realValue = ctx.GetInt64(key)
		assert.Equal(t, expectedValue, realValue)

		key = _context.NewKey("uint")
		expectedValue = uint(23)
		ctx.Set(key, expectedValue)
		realValue = ctx.GetUint(key)
		assert.Equal(t, expectedValue, realValue)

		key = _context.NewKey("uint64")
		expectedValue = uint64(1234)
		ctx.Set(key, expectedValue)
		realValue = ctx.GetUint64(key)
		assert.Equal(t, expectedValue, realValue)

		key = _context.NewKey("float64")
		expectedValue = 1.23
		ctx.Set(key, expectedValue)
		realValue = ctx.GetFloat64(key)
		assert.Equal(t, expectedValue, realValue)

		key = _context.NewKey("time.Time")
		expectedValue = time.Now()
		ctx.Set(key, expectedValue)
		realValue = ctx.GetTime(key)
		assert.Equal(t, expectedValue, realValue)

		key = _context.NewKey("time.Duration")
		expectedValue = time.Second
		ctx.Set(key, expectedValue)
		realValue = ctx.GetDuration(key)
		assert.Equal(t, expectedValue, realValue)

		key = _context.NewKey("[]string")
		expectedValue = []string{"a"}
		ctx.Set(key, expectedValue)
		realValue = ctx.GetStringSlice(key)
		assert.Equal(t, expectedValue, realValue)

		key = _context.NewKey("map[string]interface{}")
		expectedValue = map[string]interface{}{
			"a": 123,
		}
		ctx.Set(key, expectedValue)
		realValue = ctx.GetStringMap(key)
		assert.Equal(t, expectedValue, realValue)

		key = _context.NewKey("map[string]string")
		expectedValue = map[string]string{
			"a": "1234",
		}
		ctx.Set(key, expectedValue)
		realValue = ctx.GetStringMapString(key)
		assert.Equal(t, expectedValue, realValue)

		key = _context.NewKey("map[string][]string")
		expectedValue = map[string][]string{
			"a": {"1", "2"},
		}
		ctx.Set(key, expectedValue)
		realValue = ctx.GetStringMapStringSlice(key)
		assert.Equal(t, expectedValue, realValue)
	})
}
