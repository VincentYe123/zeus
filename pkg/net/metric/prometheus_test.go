package metric

import (
	"net/http"
	"os"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin/middleware"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin/response"

	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	Init()
	code := m.Run()
	os.Exit(code)
}

func TestPrometheusMiddleware(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		router := gin.New()
		router.Use(PrometheusMiddleware())
		router.GET("/", func(c *gin.Context) {
			time.Sleep(500 * time.Millisecond)
			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("internal_error", func(t *testing.T) {
		router := gin.New()
		router.Use(PrometheusMiddleware())
		router.Use(middleware.TimeoutMiddleware(ctime.Duration(time.Second)))
		router.GET("/", func(c *gin.Context) {
			time.Sleep(1100 * time.Millisecond)
			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("response-normal", func(t *testing.T) {
		router := gin.New()
		router.Use(PrometheusMiddleware())
		router.GET("/", func(c *gin.Context) {
			time.Sleep(500 * time.Millisecond)
			response.StandardJSON(c, nil, nil)
		})

		r, err := test.GinJSONRequest(router, "GET", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("response-error", func(t *testing.T) {
		router := gin.New()
		router.Use(PrometheusMiddleware())
		router.GET("/", func(c *gin.Context) {
			time.Sleep(500 * time.Millisecond)
			response.StandardJSON(c, nil, errcode.InternalError)
		})

		r, err := test.GinJSONRequest(router, "GET", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})
}

func TestGinMetricsHandler(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		router := gin.New()
		router.Use(PrometheusMiddleware())
		router.GET("/metrics", GinMetricsHandler)

		r, err := test.GinJSONRequest(router, "GET", "/metrics", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})
}
