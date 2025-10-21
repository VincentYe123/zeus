package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gitlab.qomolo.com/changqing.ye/zeus/internal"
	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/circuitbreaker"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

func TestNewHTTPClient(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {
		assert.Panics(t, func() {
			NewHTTPClient(nil)
		})
	})

	t.Run("empty config", func(t *testing.T) {
		assert.Panics(t, func() {
			NewHTTPClient(&Config{})
		})
	})

	t.Run("invalid BreakerMinSample", func(t *testing.T) {
		assert.Panics(t, func() {
			NewHTTPClient(&Config{
				RequestTimeout:   ctime.Duration(time.Second * 5),
				BreakerMinSample: -1,
			})
		})
	})

	t.Run("invalid BreakerRate", func(t *testing.T) {
		assert.Panics(t, func() {
			NewHTTPClient(&Config{
				RequestTimeout: ctime.Duration(time.Second * 5),
				BreakerRate:    1.1,
			})
		})
	})
}

func TestOpen(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client, err := Open(&Config{
			RequestTimeout: ctime.Duration(time.Second * 5),
		})
		assert.NoError(t, err)
		cfg := client.conf
		assert.Equal(t, DefaultMaxIdleConns, cfg.MaxIdleConns)
		assert.Equal(t, DefaultMaxIdleConnsPerHost, cfg.MaxIdleConnsPerHost)
		assert.Equal(t, ctime.Duration(DefaultIdleConnTimeout), cfg.IdleConnTimeout)
		assert.NotNil(t, client.conf.Config)
		assert.Equal(t, defaultPattern, cfg.StdoutPattern)
		assert.Equal(t, defaultPattern, cfg.OutPattern)
		assert.Equal(t, _infoFile, cfg.OutFile)
	})
}

func TestClone(t *testing.T) {
	t.Run("non-default clone", func(t *testing.T) {
		cfg := &Config{
			RequestTimeout:      ctime.Duration(2 * time.Second),
			ResponseBodyOut:     true,
			RequestBodyOut:      true,
			DisableBreaker:      true,
			BreakerRate:         0.5,
			BreakerMinSample:    5,
			DisableTracing:      true,
			DisableSentry:       true,
			MaxIdleConns:        5,
			MaxIdleConnsPerHost: 5,
			MaxConnsPerHost:     5,
			IdleConnTimeout:     5,
			DisableKeepAlives:   true,
			Config: &render.Config{
				Stdout:         true,
				StdoutPattern:  "pattern",
				OutDir:         "outDir",
				OutFile:        "outFile",
				OutPattern:     "outPattern",
				FileBufferSize: 5,
				MaxLogFile:     5,
				RotateSize:     5,
			},
		}
		client, err := Open(cfg)
		assert.Nil(t, err)
		cc := client.Clone()

		assert.Equal(t, client.conf.RequestTimeout, cc.conf.RequestTimeout)
		assert.Equal(t, client.conf.ResponseBodyOut, cc.conf.ResponseBodyOut)
		assert.Equal(t, client.conf.RequestBodyOut, cc.conf.RequestBodyOut)
		assert.Equal(t, client.conf.DisableBreaker, cc.conf.DisableBreaker)
		assert.Equal(t, client.conf.BreakerRate, cc.conf.BreakerRate)
		assert.Equal(t, client.conf.BreakerMinSample, cc.conf.BreakerMinSample)
		assert.Equal(t, client.conf.DisableTracing, cc.conf.DisableTracing)
		assert.Equal(t, client.conf.DisableSentry, cc.conf.DisableSentry)
		assert.Equal(t, client.conf.MaxIdleConns, cc.conf.MaxIdleConns)
		assert.Equal(t, client.conf.MaxIdleConnsPerHost, cc.conf.MaxIdleConnsPerHost)
		assert.Equal(t, client.conf.MaxConnsPerHost, cc.conf.MaxConnsPerHost)
		assert.Equal(t, client.conf.IdleConnTimeout, cc.conf.IdleConnTimeout)
		assert.Equal(t, client.conf.DisableKeepAlives, cc.conf.DisableKeepAlives)
		assert.EqualValues(t, client.conf.Config, cc.conf.Config)

		assert.Equal(t, client.client.Timeout, cc.client.Timeout)
		assert.Equal(t, client.globalContext, cc.globalContext)
		assert.Equal(t, client.breakerGroup, cc.breakerGroup)
		assert.Equal(t, client.manager, cc.manager)
	})

	t.Run("clone with timeout", func(t *testing.T) {
		cfg := &Config{
			RequestTimeout:      ctime.Duration(2 * time.Second),
			ResponseBodyOut:     true,
			RequestBodyOut:      true,
			DisableBreaker:      true,
			BreakerRate:         0.5,
			BreakerMinSample:    5,
			DisableTracing:      true,
			DisableSentry:       true,
			MaxIdleConns:        5,
			MaxIdleConnsPerHost: 5,
			MaxConnsPerHost:     5,
			IdleConnTimeout:     5,
			DisableKeepAlives:   true,
			Config: &render.Config{
				Stdout:         true,
				StdoutPattern:  "pattern",
				OutDir:         "outDir",
				OutFile:        "outFile",
				OutPattern:     "outPattern",
				FileBufferSize: 5,
				MaxLogFile:     5,
				RotateSize:     5,
			},
		}
		client, err := Open(cfg)
		assert.Nil(t, err)
		newTimeout := 3 * time.Second
		cc := client.Clone(WithTimeout(newTimeout))

		assert.Equal(t, ctime.Duration(newTimeout), cc.conf.RequestTimeout)
		assert.Equal(t, newTimeout, cc.client.Timeout)

		assert.Equal(t, client.conf.ResponseBodyOut, cc.conf.ResponseBodyOut)
		assert.Equal(t, client.conf.RequestBodyOut, cc.conf.RequestBodyOut)
		assert.Equal(t, client.conf.DisableBreaker, cc.conf.DisableBreaker)
		assert.Equal(t, client.conf.BreakerRate, cc.conf.BreakerRate)
		assert.Equal(t, client.conf.BreakerMinSample, cc.conf.BreakerMinSample)
		assert.Equal(t, client.conf.DisableTracing, cc.conf.DisableTracing)
		assert.Equal(t, client.conf.DisableSentry, cc.conf.DisableSentry)
		assert.Equal(t, client.conf.MaxIdleConns, cc.conf.MaxIdleConns)
		assert.Equal(t, client.conf.MaxIdleConnsPerHost, cc.conf.MaxIdleConnsPerHost)
		assert.Equal(t, client.conf.MaxConnsPerHost, cc.conf.MaxConnsPerHost)
		assert.Equal(t, client.conf.IdleConnTimeout, cc.conf.IdleConnTimeout)
		assert.Equal(t, client.conf.DisableKeepAlives, cc.conf.DisableKeepAlives)
		assert.EqualValues(t, client.conf.Config, cc.conf.Config)

		assert.Equal(t, client.globalContext, cc.globalContext)
		assert.Equal(t, client.breakerGroup, cc.breakerGroup)
		assert.Equal(t, client.manager, cc.manager)
	})

	t.Run("enlarge timeout", func(t *testing.T) {
		cfg := &Config{
			RequestTimeout:  ctime.Duration(500 * time.Millisecond),
			RequestBodyOut:  true,
			ResponseBodyOut: true,
			DisableTracing:  true,
			DisableBreaker:  true,
			Config: &render.Config{
				Stdout: true,
				StdoutPattern: "[%s - %e] [%t] [%U] [status: %a] [duration: %d]" +
					" %S  Endpoint: %i  URL: %M::%u , Header: %h , RequestBody: %b , ResponseBody: %B , Extra: %X",
			},
		}
		client, err := Open(cfg)
		assert.Nil(t, err)

		resp := client.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/v1/delay/%v", clientEndpoint, 1000)).
			Headers(NewJSONHeader()).
			Fetch(context.Background())
		assert.Nil(t, resp.Response)
		assert.Contains(t, resp.err.Error(), "context deadline exceeded (Client.Timeout exceeded while awaiting headers)")

		newTimeout := 1500 * time.Millisecond
		cc := client.Clone(WithTimeout(newTimeout))
		resp = cc.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/v1/delay/%v", clientEndpoint, 1000)).
			Headers(NewJSONHeader()).
			Fetch(context.Background())
		assert.Equal(t, http.StatusOK, resp.Response.StatusCode)
	})

	t.Run("shrink timeout", func(t *testing.T) {
		cfg := &Config{
			RequestTimeout:  ctime.Duration(1500 * time.Millisecond),
			RequestBodyOut:  true,
			ResponseBodyOut: true,
			DisableTracing:  true,
			DisableBreaker:  true,
			Config: &render.Config{
				Stdout: true,
				StdoutPattern: "[%s - %e] [%t] [%U] [status: %a] [duration: %d]" +
					" %S  Endpoint: %i  URL: %M::%u , Header: %h , RequestBody: %b , ResponseBody: %B , Extra: %X",
			},
		}
		client, err := Open(cfg)
		assert.Nil(t, err)

		resp := client.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/v1/delay/%v", clientEndpoint, 1000)).
			Headers(NewJSONHeader()).
			Fetch(context.Background())
		assert.Equal(t, http.StatusOK, resp.Response.StatusCode)

		newTimeout := 500 * time.Millisecond
		cc := client.Clone(WithTimeout(newTimeout))
		resp = cc.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/v1/delay/%v", clientEndpoint, 1000)).
			Headers(NewJSONHeader()).
			Fetch(context.Background())
		assert.Nil(t, resp.Response)
		assert.Contains(t, resp.err.Error(), "context deadline exceeded (Client.Timeout exceeded while awaiting headers)")
	})
}

func BenchmarkClone(b *testing.B) {
	b.SetParallelism(5)
	cfg := &Config{
		RequestTimeout:  ctime.Duration(1500 * time.Millisecond),
		RequestBodyOut:  true,
		ResponseBodyOut: true,
		DisableTracing:  true,
		DisableBreaker:  true,
		Config: &render.Config{
			Stdout: true,
			StdoutPattern: "[%s - %e] [%t] [%U] [status: %a] [duration: %d]" +
				" %S  Endpoint: %i  URL: %M::%u , Header: %h , RequestBody: %b , ResponseBody: %B , Extra: %X",
		},
	}
	client, err := Open(cfg)
	assert.Nil(b, err)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			var lc *Client
			flg := time.Now().Nanosecond() % 3
			if flg == 0 {
				lc = client
			} else if flg == 1 {
				lc = client.Clone(WithTimeout(500 * time.Millisecond))
			} else {
				lc = client.Clone(WithTimeout(1500 * time.Millisecond))
			}
			lc.Builder().
				Method(http.MethodGet).
				URL(fmt.Sprintf("http://%s/v1/delay/%v", clientEndpoint, 1000)).
				Headers(NewJSONHeader()).
				Fetch(context.Background())
		}
	})
}

func TestClient_PatchJSON(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := new(test.JSONResponse)
		err := c.Builder().
			Method(http.MethodPatch).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			JSONBody(test.JSONRequest{
				ID: "123",
			}).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodPatch, result.Method)
		assert.Equal(t, "/v1/json", result.RelativePath)
		assert.Equal(t, "123", result.ID)
	})
}

func TestClient_DeleteJSON(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := new(test.JSONResponse)
		err := c.Builder().
			Method(http.MethodDelete).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodDelete, result.Method)
		assert.Equal(t, "/v1/json", result.RelativePath)
	})
}

func TestClient_HeadJSON(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		err := c.Builder().
			Method(http.MethodHead).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			Fetch(ctx).
			Error()
		assert.Nil(t, err)
	})
}

func TestClient_PutJSON(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := new(test.JSONResponse)
		err := c.Builder().
			Method(http.MethodPut).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			JSONBody(test.JSONRequest{
				ID: "123",
			}).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodPut, result.Method)
		assert.Equal(t, "/v1/json", result.RelativePath)
		assert.Equal(t, "123", result.ID)
	})
}

func TestClient_GetJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := make([]test.JSONResponse, 0)
		err := c.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Headers(NewJSONHeader()).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, 2, len(result))
		assert.Equal(t, http.MethodGet, result[0].Method)
		assert.Equal(t, "/v1/json", result[0].RelativePath)
		assert.Equal(t, 2, result[0].Size)
	})

	t.Run("body", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		body, err := c.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Headers(NewJSONHeader()).
			Fetch(ctx).
			Body()
		assert.Nil(t, err)
		assert.Equal(t,
			"[{\"relative_path\":\"/v1/json\",\"url\":\"/v1/json?size=2\",\"method\":\"GET\",\"size\":2},"+
				"{\"relative_path\":\"/v1/json\",\"url\":\"/v1/json?size=2\",\"method\":\"GET\",\"size\":2,\"index\":1}]",
			body,
		)
	})
}

func TestClient_Post(t *testing.T) {
	t.Run("post", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := new(test.JSONResponse)
		err := c.Builder().
			Method(http.MethodPost).
			URL(fmt.Sprintf("http://%s/v1/form", clientEndpoint)).
			Headers(NewFormURLEncodedHeader()).
			Body([]byte(NewForm().Set("id", "123").Encode())).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodPost, result.Method)
		assert.Equal(t, "/v1/form", result.RelativePath)
		assert.Equal(t, "123", result.ID)
	})
}

func TestClient_PostJSON(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := new(test.JSONResponse)
		err := c.Builder().
			Method(http.MethodPost).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(nil).
			Headers(NewJSONHeader()).
			JSONBody(test.JSONRequest{
				ID: "123",
			}).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodPost, result.Method)
		assert.Equal(t, "/v1/json", result.RelativePath)
		assert.Equal(t, "123", result.ID)
	})

	t.Run("nil header", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := new(test.JSONResponse)
		err := c.Builder().
			Method(http.MethodPost).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(nil).
			Headers(nil).
			JSONBody(test.JSONRequest{
				ID: "123",
			}).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodPost, result.Method)
		assert.Equal(t, "/v1/json", result.RelativePath)
		assert.Equal(t, "123", result.ID)
	})
}

func TestClient_PostForm(t *testing.T) {
	t.Run("form", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := new(test.JSONResponse)
		err := c.Builder().
			Method(http.MethodPost).
			URL(fmt.Sprintf("http://%s/v1/form", clientEndpoint)).
			Headers(NewFormURLEncodedHeader()).
			FormBody(NewForm().Set("id", "123")).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodPost, result.Method)
		assert.Equal(t, "/v1/form", result.RelativePath)
		assert.Equal(t, "123", result.ID)
	})
}

func TestClient_PatchForm(t *testing.T) {
	t.Run("form", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := new(test.JSONResponse)
		err := c.Builder().
			Method(http.MethodPatch).
			URL(fmt.Sprintf("http://%s/v1/form", clientEndpoint)).
			Headers(NewFormURLEncodedHeader()).
			FormBody(NewForm().Set("id", "123")).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodPatch, result.Method)
		assert.Equal(t, "/v1/form", result.RelativePath)
		assert.Equal(t, "123", result.ID)
	})
}

func TestClient_PutForm(t *testing.T) {
	t.Run("form", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := new(test.JSONResponse)
		err := c.Builder().
			Method(http.MethodPut).
			URL(fmt.Sprintf("http://%s/v1/form", clientEndpoint)).
			Headers(NewFormURLEncodedHeader()).
			FormBody(NewForm().Set("id", "123")).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodPut, result.Method)
		assert.Equal(t, "/v1/form", result.RelativePath)
		assert.Equal(t, "123", result.ID)
	})
}

func TestClient_Get(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := make([]test.JSONResponse, 0)
		err := c.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			QueryParams(NewURLValue().Add("size", "2")).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, 2, len(result))
		assert.Equal(t, http.MethodGet, result[0].Method)
		assert.Equal(t, "/v1/json", result[0].RelativePath)
		assert.Equal(t, 2, result[0].Size)
	})
}

func TestClient_Patch(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := new(test.JSONResponse)
		data, err := json.Marshal(test.JSONRequest{
			ID: "123",
		})
		assert.NoError(t, err)
		err = c.Builder().
			Method(http.MethodPatch).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			Body(data).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodPatch, result.Method)
		assert.Equal(t, "/v1/json", result.RelativePath)
		assert.Equal(t, "123", result.ID)
	})
}

func TestClient_Put(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := new(test.JSONResponse)
		data, err := json.Marshal(test.JSONRequest{
			ID: "123",
		})
		assert.NoError(t, err)
		err = c.Builder().
			Method(http.MethodPut).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			Body(data).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodPut, result.Method)
		assert.Equal(t, "/v1/json", result.RelativePath)
		assert.Equal(t, "123", result.ID)
	})
}

func TestClient_Delete(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := new(test.JSONResponse)
		err := c.Builder().
			Method(http.MethodDelete).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodDelete, result.Method)
		assert.Equal(t, "/v1/json", result.RelativePath)
	})
}

func TestClient_Head(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		err := c.Builder().
			Method(http.MethodHead).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			Fetch(ctx).
			Error()
		assert.Nil(t, err)
	})
}

func TestClient_Close(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client, err := Open(&Config{
			RequestTimeout: ctime.Duration(time.Second * 5),
			Config:         &render.Config{},
		})
		assert.NoError(t, err)

		err = client.Close()
		assert.NoError(t, err)
	})
}

func TestClient_Client(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := NewHTTPClient(&Config{
			RequestTimeout: ctime.Duration(time.Second * 5),
			Config: &render.Config{
				Stdout: true,
			},
		})

		client = client.Client(&http.Client{
			Timeout: time.Second,
		})
		ct := client.GetClient()
		assert.Equal(t, time.Second, ct.Timeout)
	})
}

func TestClient_CheckRedirect(t *testing.T) {
	t.Run("redirect", func(t *testing.T) {
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		result := make([]test.JSONResponse, 0)
		err := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/redirect", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Headers(NewJSONHeader()).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, 2, len(result))
	})

	t.Run("not redirect", func(t *testing.T) {
		client := NewHTTPClient(&Config{
			RequestTimeout: ctime.Duration(time.Second * 5),
			Config: &render.Config{
				Stdout: true,
			},
		})

		client = client.CheckRedirect(func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		})
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "httpclient normal")

		err := client.Builder().
			URL(fmt.Sprintf("http://%s/v1/redirect", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Headers(NewJSONHeader()).
			Fetch(ctx).
			Error()
		assert.Error(t, err)
	})
}

func TestClient_Breaker(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := NewHTTPClient(&Config{
			RequestTimeout: ctime.Duration(time.Second * 5),
			Config: &render.Config{
				Stdout: true,
			},
		})

		client = client.Breaker("localhost", circuitbreaker.NewConsecutiveBreaker(1))
		breaker := client.breakerGroup.Get("localhost")
		assert.NotNil(t, breaker)
	})
}
