package middleware

import (
	"net/http"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin/response"

	"github.com/stretchr/testify/assert"
)

func TestTimeoutMiddleware(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		router := gin.New()
		router.Use(TimeoutMiddleware(ctime.Duration(time.Second)))
		router.GET("/", func(c *gin.Context) {
			time.Sleep(500 * time.Millisecond)
			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("timeout", func(t *testing.T) {
		router := gin.New()
		router.Use(TimeoutMiddleware(ctime.Duration(time.Second)))
		router.GET("/", func(c *gin.Context) {
			// 避免过快
			time.Sleep(time.Nanosecond)

			d, ok := c.Deadline()
			assert.False(t, ok)
			assert.False(t, d.After(time.Now()))
			assert.True(t, time.Now().Add(time.Second).After(d))

			time.Sleep(2 * time.Second)

			response.StandardJSON(c, nil, errcode.UnknownError)
		})

		r, err := test.GinJSONRequest(router, "GET", "/", nil, nil, nil)

		assert.Nil(t, err)
		assert.Equal(t, http.StatusGatewayTimeout, r.Code)
	})

	t.Run("force timeout", func(t *testing.T) {
		router := gin.New()
		router.Use(TimeoutMiddleware(ctime.Duration(time.Second)))
		router.GET("/", func(c *gin.Context) {
			// 避免过快
			time.Sleep(time.Nanosecond)

			d, ok := c.Deadline()
			assert.False(t, ok)
			assert.False(t, d.After(time.Now()))
			assert.True(t, time.Now().Add(time.Second).After(d))

			time.Sleep(5 * time.Second)

			response.StandardJSON(c, nil, errcode.UnknownError)
		})

		r, err := test.GinJSONRequest(router, "GET", "/", nil, nil, nil)

		assert.Nil(t, err)
		assert.Equal(t, http.StatusGatewayTimeout, r.Code)
	})

	t.Run("seq", func(t *testing.T) {
		test.CaptureAllStdFile(func() {
			router := gin.New()
			router.Use(gin.GetDefaultFormatter(&gin.Config{
				Config: &render.Config{
					Stdout: true,
				},
				RequestBodyOut: true,
			}))
			router.Use(TimeoutMiddleware(ctime.Duration(time.Second)))
			router.GET("/", func(c *gin.Context) {
				time.Sleep(2 * time.Second)
				c.JSON(http.StatusOK, nil)
			})

			r, err := test.GinJSONRequest(router, "GET", "/", nil, nil, nil)
			assert.Nil(t, err)
			assert.Equal(t, http.StatusGatewayTimeout, r.Code)
		}, func(inData, outData, errData []byte) {
			assert.Contains(t, string(outData), "\"error_code\":1040405,\"error_message\":\"处理超时\"")
		})
	})
}

func BenchmarkTimeoutMiddleware_zero(b *testing.B) {
	b.SetParallelism(5)
	router := gin.New()
	router.GET("/normal", func(c *gin.Context) {
		response.StandardJSON(c, nil, nil)
	})
	// 正常返回
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = test.GinJSONRequest(router, "GET", "/normal",
				nil, nil, nil)
		}
	})
}

func BenchmarkTimeoutMiddleware_second(b *testing.B) {
	b.SetParallelism(5)
	router := gin.New()
	router.Use(TimeoutMiddleware(ctime.Duration(time.Second)))
	router.GET("/normal", func(c *gin.Context) {
		response.StandardJSON(c, nil, nil)
	})
	// 正常返回
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = test.GinJSONRequest(router, "GET", "/normal",
				nil, nil, nil)
		}
	})
}

func BenchmarkTimeoutMiddleware_timeout(b *testing.B) {
	b.SetParallelism(5)
	router := gin.New()
	router.Use(TimeoutMiddleware(ctime.Duration(time.Second)))
	router.GET("/timeout", func(c *gin.Context) {
		time.Sleep(2 * time.Second)
		response.StandardJSON(c, nil, errcode.OK)
	})

	// 超时返回
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = test.GinJSONRequest(router, "GET", "/timeout",
				nil, nil, nil)
		}
	})
}

func BenchmarkTimeoutMiddleware_race(b *testing.B) {
	b.SetParallelism(5)
	router := gin.New()
	router.Use(TimeoutMiddleware(ctime.Duration(time.Second)))

	router.GET("/race", func(c *gin.Context) {
		for i := 0; i < 50; i++ {
			c.Context.Header("key", "val")
		}
		response.StandardJSON(c, nil, nil)
	})

	// 正常返回
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = test.GinJSONRequest(router, "GET", "/race",
				nil, nil, nil)
		}
	})
}
