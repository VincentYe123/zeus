package gin

import (
	"net/http"
	"testing"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"

	"github.com/stretchr/testify/assert"
)

func Test_getGinRelativePath(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		router := New()
		router.GET("/:id", func(c *Context) {
			path := GetGinRelativePath(c)
			assert.Equal(t, "/:id", path)
			c.JSON(http.StatusOK, nil)
		})

		_, err := test.GinJSONRequest(router, "GET", "/test", nil, nil, nil)
		assert.Nil(t, err)
	})

	t.Run("unknown", func(t *testing.T) {
		router := New()
		router.NoRoute(func(c *Context) {
			path := GetGinRelativePath(c)
			assert.Equal(t, "unknown", path)
		})
		router.GET("/:id", func(c *Context) {
			c.JSON(http.StatusOK, nil)
		})

		_, err := test.GinJSONRequest(router, "GET", "/test/123", nil, nil, nil)
		assert.Nil(t, err)
	})
}
