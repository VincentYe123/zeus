package httpclient

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	toxiproxy "github.com/Shopify/toxiproxy/client"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	context2 "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ratelimiter"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/zeus"
)

type invalidMarshal string

func (m invalidMarshal) MarshalJSON() ([]byte, error) {
	return nil, errors.New("invalid struct")
}

func TestSpan_ResponseBodyOut(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		result := make([]test.JSONResponse, 0)
		err := c.Builder().
			ResponseBodyOut(false).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Headers(NewJSONHeader()).
			Fetch(context.Background()).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, 2, len(result))
	})
}

func TestSpan_RequestBodyOut(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		result := new(test.JSONResponse)
		err := c.Builder().
			Method(http.MethodPost).
			RequestBodyOut(false).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			JSONBody(test.JSONRequest{
				ID: "123",
			}).
			Headers(NewJSONHeader()).
			Fetch(context.Background()).
			DecodeJSON(&result)
		assert.Nil(t, err)
		assert.Equal(t, http.MethodPost, result.Method)
		assert.Equal(t, "/v1/json", result.RelativePath)
	})
}

func TestSpan_CheckRedirect(t *testing.T) {
	t.Run("not redirect", func(t *testing.T) {
		err := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/redirect", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			CheckRedirect(func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			}).
			Headers(NewJSONHeader()).
			Fetch(context.Background()).
			Error()
		assert.Error(t, err)
	})
}

func TestSpan_BreakerMinSample(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := NewHTTPClient(&Config{
			RequestTimeout: ctime.Duration(time.Second * 5),
			Config: &render.Config{
				Stdout: true,
			},
		})

		err := client.Builder().
			URL(fmt.Sprintf("http://%s/notfound", clientEndpoint)).
			Headers(NewJSONHeader()).
			BreakerMinSample(1).
			DisableBreaker(false).
			Fetch(context.Background()).
			Error()
		assert.Error(t, err)
		assert.Equal(t, false, errcode.EqualError(errcode.BreakerOpenError, err))

		err = client.Builder().
			URL(fmt.Sprintf("http://%s/notfound", clientEndpoint)).
			Headers(NewJSONHeader()).
			BreakerMinSample(1).
			DisableBreaker(false).
			Fetch(context.Background()).
			Error()
		assert.Error(t, err)
		assert.Equal(t, true, errcode.EqualError(errcode.BreakerOpenError, err))
	})

	t.Run("invalid param", func(t *testing.T) {
		err := c.Builder().
			URL(fmt.Sprintf("http://%s/notfound", clientEndpoint)).
			Headers(NewJSONHeader()).
			BreakerMinSample(-1).
			DisableBreaker(false).
			Fetch(context.Background()).
			Error()
		assert.Error(t, err)
		assert.Equal(t, "breaker min sample is invalid", err.Error())
	})
}

func TestSpan_BreakerRate(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := NewHTTPClient(&Config{
			RequestTimeout: ctime.Duration(time.Second * 5),
			Config: &render.Config{
				Stdout: true,
			},
		})

		err := client.Builder().
			URL(fmt.Sprintf("http://%s/notfound", clientEndpoint)).
			Headers(NewJSONHeader()).
			BreakerMinSample(2).
			BreakerRate(0.6).
			DisableBreaker(false).
			Fetch(context.Background()).
			Error()
		assert.Error(t, err)
		assert.Equal(t, false, errcode.EqualError(errcode.BreakerOpenError, err))

		err = client.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Headers(NewJSONHeader()).
			BreakerMinSample(2).
			BreakerRate(0.6).
			DisableBreaker(false).
			Fetch(context.Background()).
			Error()
		assert.NoError(t, err)

		err = client.Builder().
			URL(fmt.Sprintf("http://%s/notfound", clientEndpoint)).
			Headers(NewJSONHeader()).
			BreakerMinSample(2).
			BreakerRate(0.6).
			DisableBreaker(false).
			Fetch(context.Background()).
			Error()
		assert.Error(t, err)

		err = client.Builder().
			URL(fmt.Sprintf("http://%s/notfound", clientEndpoint)).
			Headers(NewJSONHeader()).
			BreakerMinSample(2).
			BreakerRate(0.6).
			DisableBreaker(false).
			Fetch(context.Background()).
			Error()
		assert.Error(t, err)
		assert.Equal(t, true, errcode.EqualError(errcode.BreakerOpenError, err))
	})

	t.Run("invalid param", func(t *testing.T) {
		err := c.Builder().
			URL(fmt.Sprintf("http://%s/notfound", clientEndpoint)).
			Headers(NewJSONHeader()).
			BreakerRate(-0.1).
			DisableBreaker(false).
			Fetch(context.Background()).
			Error()
		assert.Error(t, err)
		assert.Equal(t, "breaker rate is invalid", err.Error())
	})
}

func TestSpan_Method(t *testing.T) {
	t.Run("invalid", func(t *testing.T) {
		err := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			Method("==").
			Fetch(context.Background()).
			Error()
		assert.Error(t, err)
		assert.Equal(t, "net/http: invalid method \"==\"", err.Error())
	})
}

func TestSpan_GetMethod(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		method := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			Method(http.MethodPost).
			GetMethod()
		assert.Equal(t, http.MethodPost, method)
	})
}

func TestSpan_GetURL(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := fmt.Sprintf("http://%s/v1/json", clientEndpoint)
		u := c.Builder().
			URL(s).
			Headers(NewJSONHeader()).
			GetURL()
		assert.Equal(t, s, u)
	})
}

func TestSpan_GetQueryParams(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		p := NewURLValue().Add("size", "2")
		v := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			QueryParams(p).
			GetQueryParams()
		assert.Equal(t, p.Values, v.Values)
	})
}

func TestSpan_GetHeaders(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		h := NewJSONHeader().Add("key", "value")
		v := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(h).
			GetHeaders()
		assert.Equal(t, h.Header, v.Header)
	})
}

func TestSpan_GetBody(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		data := []byte(NewForm().Add("id", "123").Encode())
		v := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/form", clientEndpoint)).
			Headers(NewFormURLEncodedHeader()).
			Body(data).
			GetBody()
		assert.Equal(t, data, v)
	})
}

func TestSpan_FormBody(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		f := NewForm().Add("id", "123")
		v := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/form", clientEndpoint)).
			Headers(NewFormURLEncodedHeader()).
			FormBody(f).
			GetBody()
		assert.Equal(t, []byte(f.Encode()), v)
	})

	t.Run("nil", func(t *testing.T) {
		v := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/form", clientEndpoint)).
			Headers(NewFormURLEncodedHeader()).
			FormBody(nil).
			GetBody()
		assert.Nil(t, v)
	})
}

func TestSpan_JSONBody(t *testing.T) {
	t.Run("invalid marshal", func(t *testing.T) {
		err := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewFormURLEncodedHeader()).
			JSONBody(invalidMarshal("abc")).
			GetError()
		assert.Error(t, err)
	})
}

func TestSpan_DegradedJSONResponse(t *testing.T) {
	t.Run("invalid marshal", func(t *testing.T) {
		err := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewFormURLEncodedHeader()).
			DegradedJSONResponse(invalidMarshal("abc")).
			GetError()
		assert.Error(t, err)
	})
}

func TestSpan_EmptyFilterFunc(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		res := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			EmptyFilterFunc().
			Headers(NewJSONHeader()).
			Fetch(context.Background())
		assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
		assert.NoError(t, res.Error())
	})
}

func TestSpan_FilterFunc(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		res := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			FilterFunc(func(request *http.Request, response *http.Response) error {
				if response.StatusCode == http.StatusInternalServerError {
					return nil
				}
				return errors.New("invalid code")
			}).
			Headers(NewJSONHeader()).
			Fetch(context.Background())
		assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
		assert.NoError(t, res.Error())
	})
}

func TestSpan_Fetch(t *testing.T) {
	t.Run("error", func(t *testing.T) {
		err := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			BreakerRate(-1).
			Fetch(context.Background()).
			Error()
		assert.Error(t, err)
		assert.Equal(t, "breaker rate is invalid", err.Error())
	})

	t.Run("empty header", func(t *testing.T) {
		res := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Fetch(context.Background())
		assert.NoError(t, res.Error())
		assert.Equal(t, GetDefaultHeader().Header, res.Request.Header)
	})

	t.Run("service name", func(t *testing.T) {
		projectName := "zeus"
		appName := "unit-test"
		os.Setenv(zeus.SystemEnvProjectName, projectName)
		os.Setenv(zeus.SystemEnvAppName, appName)
		res := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Fetch(context.Background())
		assert.NoError(t, res.Error())
		assert.Equal(t, fmt.Sprintf("%s-%s", projectName, appName), res.Request.Header.Get(RequestServiceHeader))
	})

	t.Run("client ip", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), context2.KeyClientIP, "1024")

		res := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Fetch(ctx)
		assert.NoError(t, res.Error())
		assert.Equal(t, "1024", res.Request.Header.Get(gin.ZeusPlatform))
	})

	t.Run("timeout", func(t *testing.T) {
		tc, err := clientProxy.AddToxic("limit resend",
			"timeout", "",
			1, toxiproxy.Attributes{
				"timeout": 0,
			})
		assert.NoError(t, err)
		defer func() {
			_ = clientProxy.RemoveToxic(tc.Name)
		}()

		st := time.Now()
		res := c.Builder().
			RequestTimeout(time.Second).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Fetch(context.Background())
		assert.Error(t, res.Error())
		assert.Contains(t, res.Error().Error(), context.DeadlineExceeded.Error())
		assert.LessOrEqual(t, time.Since(st).Nanoseconds(), (time.Second * 2).Nanoseconds())
		assert.GreaterOrEqual(t, time.Since(st).Nanoseconds(), (time.Second).Nanoseconds())
	})
}

func TestSpan_DisableSentry(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		cfg := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			DisableSentry(false).
			GetConfig()
		assert.Equal(t, false, cfg.DisableSentry)
	})
}

func TestSpan_DisableTracing(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		cfg := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			DisableTracing(false).
			GetConfig()
		assert.Equal(t, false, cfg.DisableSentry)
	})
}

func TestSpan_GetDuration(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		beforeTime := time.Now()

		result := make([]test.JSONResponse, 0)
		span := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Headers(NewJSONHeader())
		err := span.Fetch(context.Background()).
			DecodeJSON(&result)

		afterTime := time.Now()

		assert.Nil(t, err)
		assert.Equal(t, 2, len(result))
		assert.Less(t, beforeTime.UnixNano(), span.GetStartTime().UnixNano())
		assert.Greater(t, afterTime.UnixNano(), span.GetEndTime().UnixNano())
		assert.Greater(t, afterTime.Sub(beforeTime).Nanoseconds(), span.GetDuration().Nanoseconds())
	})
}

func TestSpan_GetURLBreaker(t *testing.T) {
	t.Run("invalid url", func(t *testing.T) {
		breaker, err := c.Builder().
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			Headers(NewJSONHeader()).
			GetURLBreaker("http://user^:passwo^rd@abc.com/")
		assert.Error(t, err)
		assert.True(t, strings.Contains(err.Error(), "invalid userinfo"))
		assert.Nil(t, breaker)
	})
}

func TestSpan_AccessStatusCode(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		resp := c.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
			QueryParams(NewURLValue().Add("size", "2")).
			Headers(NewJSONHeader()).
			Fetch(context.Background())
		assert.Nil(t, resp.Error())
		assert.Equal(t, resp.StatusCode, http.StatusOK)
	})

	t.Run("filter", func(t *testing.T) {
		resp := c.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/notfound", clientEndpoint)).
			Headers(NewJSONHeader()).
			Fetch(context.Background())
		assert.NotNil(t, resp.Error())
	})

	t.Run("all", func(t *testing.T) {
		resp := c.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/notfound", clientEndpoint)).
			Headers(NewJSONHeader()).
			AccessStatusCode().
			Fetch(context.Background())
		assert.Nil(t, resp.Error())
		assert.Equal(t, resp.StatusCode, http.StatusNotFound)
	})

	t.Run("access", func(t *testing.T) {
		resp := c.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/notfound", clientEndpoint)).
			Headers(NewJSONHeader()).
			AccessStatusCode(http.StatusNotFound).
			Fetch(context.Background())
		assert.Nil(t, resp.Error())
		assert.Equal(t, resp.StatusCode, http.StatusNotFound)
	})
}

func TestSpan_RequestTimeout(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		err := c.Builder().
			Method(http.MethodPost).
			URL(fmt.Sprintf("http://%s/v1/form", clientEndpoint)).
			FormBody(NewForm().Add("id", "1").Add("sleep_second", "1")).
			Headers(NewFormURLEncodedHeader()).
			Fetch(context.Background()).
			Error()
		assert.Nil(t, err)
	})

	t.Run("timeout", func(t *testing.T) {
		err := c.Builder().
			Method(http.MethodPost).
			URL(fmt.Sprintf("http://%s/v1/form", clientEndpoint)).
			FormBody(NewForm().Add("id", "1").Add("sleep_second", "2")).
			Headers(NewFormURLEncodedHeader()).
			RequestTimeout(time.Second).
			Fetch(context.Background()).
			Error()
		assert.Error(t, err)
	})
}

func TestSpan_SerialRetry(t *testing.T) {
	t.Run("default success", func(t *testing.T) {
		resp := c.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/v1/retry/%v", clientEndpoint, http.StatusOK)).
			Headers(NewJSONHeader()).
			Retry(5, ratelimiter.DefaultSimpleExponentialRateLimiter()).
			Fetch(context.Background())
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("fully retry", func(t *testing.T) {
		resp := c.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/v1/retry/%v", clientEndpoint, http.StatusCreated)).
			Headers(NewJSONHeader()).
			Retry(3, ratelimiter.DefaultSimpleExponentialRateLimiter()).
			Fetch(context.Background())
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	t.Run("more terminateStatusCodes", func(t *testing.T) {
		resp := c.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/v1/retry/%v", clientEndpoint, http.StatusCreated)).
			Headers(NewJSONHeader()).
			Retry(5, ratelimiter.DefaultSimpleExponentialRateLimiter(), http.StatusCreated).
			Fetch(context.Background())
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	t.Run("POST panic", func(t *testing.T) {
		assert.Panics(t, func() {
			resp := c.Builder().
				Method(http.MethodPost).
				URL(fmt.Sprintf("http://%s/v1/retry/%v", clientEndpoint, http.StatusOK)).
				Headers(NewJSONHeader()).
				Retry(5, ratelimiter.DefaultSimpleExponentialRateLimiter()).
				Fetch(context.Background())
			fmt.Println(resp)
		})
	})

	t.Run("return in advance", func(t *testing.T) {
		resp := c.Builder().
			Method(http.MethodGet).
			URL(fmt.Sprintf("http://%s/v1/retry/sleep/%v", clientEndpoint, http.StatusCreated)).
			Headers(NewJSONHeader()).
			Retry(10, ratelimiter.NewSimpleExponentialRateLimiter(500*time.Millisecond, 2*time.Second)).
			Fetch(context.Background())
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

func TestFileUpload(t *testing.T) {
	t.Skip("need files")
	t.Run("upload file", func(t *testing.T) {
		URL := fmt.Sprintf("http://%s/fileUpload", clientEndpoint)
		fileField := "file"
		filePath := "./alg.pdf"
		f, err := os.Open(filePath)
		assert.Nil(t, err)
		defer f.Close()
		c.Builder().
			Method(http.MethodPost).
			URL(URL).
			WriteFields(map[string]string{"key": "val"}).
			UploadFile(fileField, filepath.Base(filePath), f).Fetch(context.Background())
	})
	t.Run("Body and UploadFile used simultaneously", func(t *testing.T) {
		URL := fmt.Sprintf("http://%s/fileUpload", clientEndpoint)
		fileField := "file"
		filePath := "./README.md"
		f, err := os.Open(filePath)
		assert.Nil(t, err)
		defer f.Close()
		err = c.Builder().
			Method(http.MethodPost).
			URL(URL).
			Body([]byte{}).
			WriteFields(map[string]string{"key": "val"}).
			UploadFile(fileField, filepath.Base(filePath), f).Fetch(context.Background()).
			Error()
		assert.EqualError(t, err, "Body and UploadFile of httpclient used simultaneously: 1040400:请求错误")
	})
}
