package gin

import (
	"fmt"
	"net/http"
	"testing"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/null"

	"github.com/gin-gonic/gin/binding"
	"github.com/stretchr/testify/assert"
)

type bindingStruct struct {
	A null.Int `form:"a" json:"a,omitempty" binding:"gte=1"`
	B int      `form:"b" json:"b,omitempty" binding:"gte=1"`
	C *int     `form:"c" json:"c,omitempty" binding:"gte=1"`
}

func TestNewV10Validator(t *testing.T) {
	t.Run("lazy", func(t *testing.T) {
		validator := NewV10Validator()
		assert.NotNil(t, validator.Engine())
	})

	t.Run("normal", func(t *testing.T) {
		router := New()
		binding.Validator = NewV10Validator()
		router.GET("/", func(c *Context) {
			s := new(bindingStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET", "/?b=0&a=1&c=1", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("ptr", func(t *testing.T) {
		router := New()
		binding.Validator = NewV10Validator()
		router.GET("/", func(c *Context) {
			s := new(bindingStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET", "/?b=1&a=1&c=0", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("invalid type", func(t *testing.T) {
		router := New()
		binding.Validator = NewV10Validator()
		router.GET("/", func(c *Context) {
			s := 1
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET", "/?b=0&a=1&c=1", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("null", func(t *testing.T) {
		router := New()
		binding.Validator = NewV10Validator()
		router.GET("/", func(c *Context) {
			s := new(bindingStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			fmt.Printf("%#v\n", s)

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET", "/?a=0&b=1&c=1", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})
}
