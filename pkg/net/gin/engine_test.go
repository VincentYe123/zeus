package gin

import (
	"net/http"
	"testing"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"

	"github.com/stretchr/testify/assert"
)

func TestEngine_Use(t *testing.T) {
	t.Run("ptr_change", func(t *testing.T) {
		e := New()
		var accessList _context.Key = "access_list"
		e.Use(func(c *Context) {
			c.Set(accessList, []string{"common"})
			c.Next()
		})

		g1 := e.Group("/v1", func(c *Context) {
			itf, ok := c.Get(accessList)
			assert.True(t, ok)
			c.Set(accessList, append(itf.([]string), "v1"))
			c.Next()
		})
		g1.GET("/handle", func(c *Context) {
			itf, ok := c.Get(accessList)
			assert.True(t, ok)
			list := itf.([]string)
			assert.Equal(t, 2, len(list))
			assert.Equal(t, "common", list[0])
			assert.Equal(t, "v1", list[1])
			c.JSON(http.StatusOK, nil)
		})

		g2 := e.Group("/v2", func(c *Context) {
			list, ok := c.Get(accessList)
			assert.True(t, ok)
			c.Set(accessList, append(list.([]string), "v2"))
			c.Next()
		})
		g2.GET("/handle", func(c *Context) {
			itf, ok := c.Get(accessList)
			assert.True(t, ok)
			list := itf.([]string)
			assert.Equal(t, 2, len(list))
			assert.Equal(t, "common", list[0])
			assert.Equal(t, "v2", list[1])
			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(e, "GET", "/v1/handle", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)

		r, err = test.GinJSONRequest(e, "GET", "/v2/handle", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})
}

func TestDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		e := Default()
		e.GetOriginEngine().HandleMethodNotAllowed = true
		e.NoRoute(func(c *Context) {
			c.JSON(http.StatusInternalServerError, nil)
		})
		e.NoMethod(func(c *Context) {
			c.JSON(http.StatusBadRequest, nil)
		})
		e.Handle("GET", "/", func(c *Context) {
			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(e, "GET", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)

		r, err = test.GinJSONRequest(e, "GET", "/v1", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)

		r, err = test.GinJSONRequest(e, "POST", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusBadRequest, r.Code)
	})
}
