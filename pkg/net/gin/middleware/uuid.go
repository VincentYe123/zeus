package middleware

import (
	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"

	"github.com/gofrs/uuid/v5"
)

const requestIDHeader = "Zeus-Request-ID"

// SetDefaultContextValueMiddleware 设置context中默认值中间件
func SetDefaultContextValueMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetString(_context.KeyUUID)
		if id == "" {
			id = c.GetString(_context.KeyTraceID)
			if id == "" {
				id = uuid.Must(uuid.NewV4()).String()
			}
			c.Set(_context.KeyUUID, id)
		}

		c.Header(requestIDHeader, id)
		c.Set(_context.KeyRequestPath, gin.GetGinRelativePath(c))
		c.Set(_context.KeyRequestMethod, c.Request.Method)
		c.Set(_context.KeyClientIP, c.ClientIP())

		c.Next()
	}
}
