package log

import (
	"context"
	"strings"
	"testing"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"

	"github.com/stretchr/testify/assert"
)

func TestDefaultBatchHandler_Log(t *testing.T) {
	t.Run("min level info", func(t *testing.T) {
		Init(&Config{
			Config: &render.Config{
				Stdout: true,
			},
			V: int(_warnLevel),
		})

		test.CaptureAllStdFile(func() {
			Info("hello %s", "world")
			Infov(context.Background(), map[string]interface{}{
				"key":   2222222,
				"test2": "test",
			})
			Infoc(context.Background(), "keys: %s %s...", "key1", "key2")
		}, func(inData, outData, errData []byte) {
			assert.Empty(t, outData)
		})
	})

	t.Run("min level warn", func(t *testing.T) {
		Init(&Config{
			Config: &render.Config{
				Stdout: true,
			},
			V: int(_warnLevel),
		})

		test.CaptureAllStdFile(func() {
			Warn("hello %s", "world")
			Warnv(context.Background(), map[string]interface{}{
				"key":   2222222,
				"test2": "test",
			})
			Warnc(context.Background(), "keys: %s %s...", "key1", "key2")
		}, func(inData, outData, errData []byte) {
			assert.Empty(t, outData)
			assert.Equal(t, true, strings.Contains(
				string(errData),
				"\"level\":\"WARN\",\"message\":{\"log\":\"hello world\",\"title\":\"LOG\"}",
			))
		})
	})

	t.Run("filter", func(t *testing.T) {
		Init(&Config{
			Config: &render.Config{
				Stdout: true,
			},
			Filter: []string{
				"key",
			},
		})

		test.CaptureAllStdFile(func() {
			Info("hello %s", "world")
			Infov(context.Background(), map[string]interface{}{
				"key":   2222222,
				"test2": "test",
			})
			Infoc(context.Background(), "keys: %s %s...", "key1", "key2")
		}, func(inData, outData, errData []byte) {
			assert.Equal(t, true, strings.Contains(
				string(outData),
				"\"level\":\"INFO\",\"message\":{\"key\":\"***\",\"test2\":\"test\",\"title\":\"LOG\"}",
			))
		})
	})

	t.Run("override source", func(t *testing.T) {
		ctx := context.Background()

		test.CaptureAllStdFile(func() {
			Infov(ctx, map[string]interface{}{
				"source": "test",
			})
		}, func(inData, outData, errData []byte) {
			assert.Equal(t, true, strings.Contains(
				string(outData),
				"\"level\":\"INFO\",\"message\":{\"title\":\"LOG\"},\"source\":\"test\"",
			))
		})
	})
}
