package gin

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGetRequestFromContext(t *testing.T) {
	t.Run("header param", func(t *testing.T) {
		testPasswd := "1234qwer"        // 用户密码
		testHeaderKey := "zeus-user-id" // header参数键

		ctx := &gin.Context{}
		ctx.Request = &http.Request{Header: http.Header{}}
		ctx.Request.Header.Add(testHeaderKey, testPasswd)

		request, err := GetRequestFromContext(ctx)
		assert.Nil(t, err)
		assert.Equal(t, testPasswd, request.Header.Get(testHeaderKey))
	})
}
