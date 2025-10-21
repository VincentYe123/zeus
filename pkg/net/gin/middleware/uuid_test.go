package middleware

import (
	"net/http"
	"testing"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	_gin "gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"

	"github.com/stretchr/testify/assert"
)

func TestSetDefaultContextValueMiddleware(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		router := _gin.New()
		router.Use(SetDefaultContextValueMiddleware())
		router.GET("/", func(c *_gin.Context) {
			assert.NotEmpty(t, c.GetString(_context.KeyUUID))
			assert.NotEmpty(t, c.GetString(_context.KeyRequestMethod))
			assert.NotEmpty(t, c.GetString(_context.KeyRequestPath))
		})

		r, err := test.GinJSONRequest(router, "GET", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
		assert.NotEmpty(t, r.Header().Get(requestIDHeader))
	})
}
