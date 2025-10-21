package log

import (
	"context"
	"io/ioutil"
	"os"
	"strings"
	"testing"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

// testLogDir 测试日志目录
const testLogDir = "testlog"

func TestMain(m *testing.M) {
	ret := m.Run()
	_ = os.RemoveAll(testLogDir)
	os.Exit(ret)
}

func testLog(t *testing.T) {
	t.Run("Error", func(t *testing.T) {
		Error("hello %s", "world")
		Errorv(context.Background(), map[string]interface{}{
			"key":   2222222,
			"test2": "test",
		})
		Errorc(context.Background(), "keys: %s %s...", "key1", "key2")
	})
	t.Run("Warn", func(t *testing.T) {
		Warn("hello %s", "world")
		Warnv(context.Background(), map[string]interface{}{
			"key":   2222222,
			"test2": "test",
		})
		Warnc(context.Background(), "keys: %s %s...", "key1", "key2")
	})
	t.Run("Info", func(t *testing.T) {
		Info("hello %s", "world")
		Infov(context.Background(), map[string]interface{}{
			"key":   2222222,
			"test2": "test",
		})
		Infoc(context.Background(), "keys: %s %s...", "key1", "key2")
	})
	t.Run("Debug", func(t *testing.T) {
		Debug("hello %s", "world")
		Debugv(context.Background(), map[string]interface{}{
			"key":   2222222,
			"test2": "test",
		})
		Debugc(context.Background(), "keys: %s %s...", "key1", "key2")
	})
}

func TestInit(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {
		Init(nil)

		test.CaptureAllStdFile(func() {
			testLog(t)
		}, func(inData, outData, errData []byte) {
			assert.Equal(t, true, strings.Contains(
				string(outData),
				"\"level\":\"DEBUG\",\"message\":{\"log\":\"hello world\",\"title\":\"LOG\"}",
			))
			assert.Equal(t, true, strings.Contains(
				string(outData),
				"\"level\":\"INFO\",\"message\":{\"log\":\"hello world\",\"title\":\"LOG\"}",
			))
			assert.Equal(t, true, strings.Contains(
				string(errData),
				"\"level\":\"ERROR\",\"message\":{\"log\":\"hello world\",\"title\":\"LOG\"}",
			))
			assert.Equal(t, true, strings.Contains(
				string(errData),
				"\"level\":\"WARN\",\"message\":{\"log\":\"hello world\",\"title\":\"LOG\"}",
			))
		})

		assert.Equal(t, nil, Close())
	})

	t.Run("nil render config", func(t *testing.T) {
		Init(&Config{})

		test.CaptureAllStdFile(func() {
			testLog(t)
		}, func(inData, outData, errData []byte) {
			assert.Empty(t, outData)
			assert.Empty(t, errData)
		})

		assert.Equal(t, nil, Close())
	})

	t.Run("stdout", func(t *testing.T) {
		conf := &Config{
			Config: &render.Config{
				Stdout: true,
			},
		}
		Init(conf)

		test.CaptureAllStdFile(func() {
			testLog(t)
		}, func(inData, outData, errData []byte) {
			assert.Equal(t, true, strings.Contains(
				string(outData),
				"\"level\":\"DEBUG\",\"message\":{\"log\":\"hello world\",\"title\":\"LOG\"}",
			))
			assert.Equal(t, true, strings.Contains(
				string(outData),
				"\"level\":\"INFO\",\"message\":{\"log\":\"hello world\",\"title\":\"LOG\"}",
			))
			assert.Equal(t, true, strings.Contains(
				string(errData),
				"\"level\":\"ERROR\",\"message\":{\"log\":\"hello world\",\"title\":\"LOG\"}",
			))
			assert.Equal(t, true, strings.Contains(
				string(errData),
				"\"level\":\"WARN\",\"message\":{\"log\":\"hello world\",\"title\":\"LOG\"}",
			))
		})

		assert.Equal(t, nil, Close())
	})

	t.Run("outdir", func(t *testing.T) {
		conf := &Config{
			Config: &render.Config{
				OutDir: testLogDir,
			},
		}
		Init(conf)

		testLog(t)

		fis, err := ioutil.ReadDir(testLogDir)
		assert.NoError(t, err)
		assert.Equal(t, len(fis), 3)

		assert.Equal(t, nil, Close())
	})
}

func TestSetFormat(t *testing.T) {
	t.Run("stdout", func(t *testing.T) {
		conf := &Config{
			Config: &render.Config{
				Stdout: true,
			},
		}
		Init(conf)
		SetFormat("%t %M %J{m}")

		test.CaptureAllStdFile(func() {
			testLog(t)
		}, func(inData, outData, errData []byte) {
			assert.True(t, strings.Contains(string(outData),
				"LOG hello world {\"message\":{\"log\":\"hello world\",\"title\":\"LOG\"}}\n"))
		})
	})

	t.Run("outdir", func(t *testing.T) {
		conf := &Config{
			Config: &render.Config{
				OutDir: testLogDir,
			},
		}
		Init(conf)
		SetFormat("%t %J{m}")

		testLog(t)
		fis, err := ioutil.ReadDir(testLogDir)
		assert.NoError(t, err)
		assert.LessOrEqual(t, len(fis), 3)
	})
}

func BenchmarkInfov(b *testing.B) {
	b.Run("parallel", func(b *testing.B) {
		ctx := context.Background()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				Infov(ctx, map[string]interface{}{
					"int":  34,
					"test": "hello",
					"hhh":  "hhhh",
				})
			}
		})
	})

	b.Run("contrast cpu", func(b *testing.B) {
		b.Run("logrus", func(b *testing.B) {
			logrus.SetFormatter(&logrus.JSONFormatter{})
			logrus.SetOutput(os.Stdout)
			logrus.SetReportCaller(true)
			b.ResetTimer()
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				logrus.Info("this is a message")
			}
		})

		b.Run("library", func(b *testing.B) {
			ctx := context.Background()
			conf := &Config{
				Config: &render.Config{
					Stdout: true,
				},
			}
			Init(conf)
			b.ResetTimer()
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				Infov(ctx, map[string]interface{}{
					"message": "this is a message",
				})
			}

			b.StopTimer()
			err := Close()
			assert.NoError(b, err)
		})
	})

	b.Run("contrast memory", func(b *testing.B) {
		b.Run("library", func(b *testing.B) {
			conf := &Config{
				Config: &render.Config{
					Stdout: true,
				},
			}
			Init(conf)
			ctx := context.Background()
			b.ResetTimer()

			for i := 0; i < 10000; i++ {
				Infov(ctx, map[string]interface{}{
					"message": "this is a message",
				})
			}
		})

		b.Run("logrus", func(b *testing.B) {
			logrus.SetFormatter(&logrus.JSONFormatter{})
			logrus.SetOutput(os.Stdout)
			logrus.SetReportCaller(true)
			b.ResetTimer()

			for i := 0; i < 10000; i++ {
				logrus.Info("this is a message")
			}
		})
	})
}

func BenchmarkInfoc(b *testing.B) {
	b.Run("parallel", func(b *testing.B) {
		conf := &Config{
			Config: &render.Config{
				Stdout: true,
			},
		}
		type Response struct {
			Code    int    `json:"errcode"`
			Message string `json:"errmsg"`
		}
		Init(conf)
		b.ResetTimer()
		b.ReportAllocs()

		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				r := Response{
					Code:    10,
					Message: "abc",
				}
				Infoc(context.Background(), "%#v", r)
			}
		})

		b.StopTimer()
	})
}
