package gin

import (
	"net/http"
	"testing"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCustomHandler(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		e := New()
		e.Handle("GET", "/", CustomHandler(func(c *gin.Context) {
			c.JSON(http.StatusOK, nil)
		}))

		r, err := test.GinJSONRequest(e, "GET", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})
}
