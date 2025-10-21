package middleware

import (
	"time"

	_timeout "github.com/gin-contrib/timeout"
	_gin "github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin/response"
)

// TimeoutMiddleware 作用于服务器所有接口的中间件，向单一接口注册同样会作用于所有接口
func TimeoutMiddleware(timeout ctime.Duration) gin.HandlerFunc {
	return gin.CustomHandler(_timeout.New(
		_timeout.WithTimeout(time.Duration(timeout)),
		_timeout.WithResponse(func(c *_gin.Context) {
			c.Set(_context.KeyErrCode.ToString(), errcode.GatewayTimeout)

			statusCode := errcode.GatewayTimeout.StatusCode()
			renderData := new(response.V1Response).WithErrCode(errcode.GatewayTimeout)
			c.Render(statusCode, render.JSON{Data: renderData})
		}),
	))
}
