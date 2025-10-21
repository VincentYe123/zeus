package gin

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

// GetRequestFromContext 获取http详细请求体
func GetRequestFromContext(ctx context.Context) (*http.Request, error) {
	req, ok := ctx.Value(0).(*http.Request)
	if !ok {
		return nil, errors.New("context doesn't contain *http.Request")
	}
	return req, nil
}

func CreateGinTestContext(w http.ResponseWriter) (c *Context, r *gin.Engine) {
	ctx, engine := gin.CreateTestContext(w)
	return FromOriginContext(ctx), engine
}
