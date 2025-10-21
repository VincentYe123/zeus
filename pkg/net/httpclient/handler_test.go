package httpclient

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gitlab.qomolo.com/changqing.ye/zeus/internal"
	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

func TestGetBreakerHandler(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := NewHTTPClient(&Config{
			RequestTimeout: ctime.Duration(time.Second * 5),
			Config: &render.Config{
				Stdout: true,
			},
		})

		for i := 0; i < 10; i++ {
			result := make([]test.JSONResponse, 0)
			err := client.Builder().
				URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
				QueryParams(NewURLValue().Add("size", "2")).
				Headers(NewJSONHeader()).
				DisableBreaker(false).
				Fetch(context.Background()).
				DecodeJSON(&result)
			assert.Nil(t, err)
		}
		for i := 0; i < 5; i++ {
			result := make([]test.JSONResponse, 0)
			err := client.Builder().
				URL(fmt.Sprintf("http://%s/notfound", clientEndpoint)).
				Headers(NewJSONHeader()).
				DisableBreaker(false).
				Fetch(context.Background()).
				DecodeJSON(&result)
			assert.Error(t, err)
			assert.Equal(t, false, errcode.EqualError(errcode.BreakerOpenError, err))
		}
	})

	t.Run("degraded", func(t *testing.T) {
		client := NewHTTPClient(&Config{
			RequestTimeout: ctime.Duration(time.Second * 5),
			Config: &render.Config{
				Stdout: true,
			},
		})

		for i := 0; i < 10; i++ {
			result := make([]test.JSONResponse, 0)
			err := client.Builder().
				URL(fmt.Sprintf("http://%s/notfound", clientEndpoint)).
				Headers(NewJSONHeader()).
				DisableBreaker(false).
				Fetch(context.Background()).
				DecodeJSON(&result)
			assert.Error(t, err)
			assert.Equal(t, false, errcode.EqualError(errcode.BreakerOpenError, err))
		}
		for i := 0; i < 10; i++ {
			result := make([]test.JSONResponse, 0)
			res := client.Builder().
				URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
				QueryParams(NewURLValue().Add("size", "2")).
				Headers(NewJSONHeader()).
				DisableBreaker(false).
				DegradedJSONResponse([]test.JSONResponse{
					{
						ID: "DegradedJSONResponse",
					},
				}).
				Fetch(context.Background())
			err := res.DecodeJSON(&result)
			assert.NoError(t, err)
			if res.IsDegraded() {
				assert.Equal(t, 1, len(result))
				assert.Equal(t, "DegradedJSONResponse", result[0].ID)
			} else {
				assert.Equal(t, 2, len(result))
			}
		}
	})

	t.Run("invalid url", func(t *testing.T) {
		span := c.Builder().
			URL("http://user^:passwo^rd@abc.com/").
			Headers(NewJSONHeader()).
			DisableBreaker(false)
		GetBreakerHandler()(span)
		err := span.GetError()
		assert.Error(t, err)
		assert.True(t, strings.Contains(err.Error(), "invalid userinfo"))
	})
}

func TestGetSentryHandler(t *testing.T) {
	t.Run("disable", func(t *testing.T) {
		client := NewHTTPClient(&Config{
			RequestTimeout: ctime.Duration(time.Second * 5),
			Config: &render.Config{
				Stdout: true,
			},
		})

		result := make([]test.JSONResponse, 0)
		err := client.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Headers(NewJSONHeader()).
			DisableSentry(true).
			Fetch(context.Background()).
			DecodeJSON(&result)
		assert.Nil(t, err)
	})
}

func TestGetTracingHandler(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := NewHTTPClient(&Config{
			RequestTimeout: ctime.Duration(time.Second * 5),
			Config: &render.Config{
				Stdout: true,
			},
		})

		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}

		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracer, "unittest")
		result := make([]test.JSONResponse, 0)
		err := client.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Headers(NewJSONHeader()).
			DisableTracing(false).
			Fetch(ctx).
			DecodeJSON(&result)
		assert.Nil(t, err)
	})

	t.Run("timeout error", func(t *testing.T) {
		client := NewHTTPClient(&Config{
			RequestTimeout: ctime.Duration(time.Second),
			Config: &render.Config{
				Stdout: true,
			},
		})

		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}

		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracer, "unittest")
		err := client.Builder().
			Method(http.MethodPost).
			URL(fmt.Sprintf("http://%s/v1/form", clientEndpoint)).
			FormBody(NewForm().Add("id", "1").Add("sleep_second", "2")).
			Headers(NewFormURLEncodedHeader()).
			Fetch(ctx).
			Error()
		assert.Error(t, err)
	})
}
