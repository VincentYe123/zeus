package gin

import (
	"github.com/gin-gonic/gin"
)

// HandlerFunc 自定义处理方法
type HandlerFunc func(*Context)

// OriginHandler 转换为gin默认处理方法
func (h HandlerFunc) OriginHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		h(FromOriginContext(c))
	}
}

// OriginHandlers 转换为gin默认处理方法
func OriginHandlers(handlers ...HandlerFunc) []gin.HandlerFunc {
	ginHandlers := make([]gin.HandlerFunc, len(handlers))
	for i, m := range handlers {
		ginHandlers[i] = m.OriginHandler()
	}
	return ginHandlers
}

// CustomHandler 自定义处理方法
func CustomHandler(handler gin.HandlerFunc) HandlerFunc {
	return func(c *Context) {
		handler(c.Context)
	}
}
