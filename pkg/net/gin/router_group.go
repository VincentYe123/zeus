package gin

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RouterGroup 自定义路由组
type RouterGroup struct {
	// 原始路由组
	*gin.RouterGroup
	// engine 自定义引擎
	engine *Engine
}

// NewRouterGroup 新建自定义路由组
func NewRouterGroup(e *Engine) RouterGroup {
	return RouterGroup{
		engine:      e,
		RouterGroup: &e.GetOriginEngine().RouterGroup,
	}
}

// GetOriginRouterGroup 获取原始路由组
func (group *RouterGroup) GetOriginRouterGroup() *gin.RouterGroup {
	return group.RouterGroup
}

// getEngine 获取自定义引擎
func (group *RouterGroup) getEngine() *Engine {
	return group.engine
}

// Group 重写Group
func (group *RouterGroup) Group(relativePath string, handlers ...HandlerFunc) *RouterGroup {
	g := RouterGroup{
		engine:      group.getEngine(),
		RouterGroup: group.RouterGroup.Group(relativePath, OriginHandlers(handlers...)...),
	}
	return &g
}

// Use 重写Use
func (group *RouterGroup) Use(middleware ...HandlerFunc) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.Use(OriginHandlers(middleware...)...),
	)
}

// Handle 重写Handle
func (group *RouterGroup) Handle(httpMethod, relativePath string, handlers ...HandlerFunc) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.Handle(httpMethod, relativePath, OriginHandlers(handlers...)...),
	)
}

// Any 重写Any
func (group *RouterGroup) Any(relativePath string, handlers ...HandlerFunc) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.Any(relativePath, OriginHandlers(handlers...)...),
	)
}

// GET 重写GET
func (group *RouterGroup) GET(relativePath string, handlers ...HandlerFunc) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.GET(relativePath, OriginHandlers(handlers...)...),
	)
}

// POST 重写POST
func (group *RouterGroup) POST(relativePath string, handlers ...HandlerFunc) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.POST(relativePath, OriginHandlers(handlers...)...),
	)
}

// DELETE 重写DELETE
func (group *RouterGroup) DELETE(relativePath string, handlers ...HandlerFunc) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.DELETE(relativePath, OriginHandlers(handlers...)...),
	)
}

// PATCH 重写PATCH
func (group *RouterGroup) PATCH(relativePath string, handlers ...HandlerFunc) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.PATCH(relativePath, OriginHandlers(handlers...)...),
	)
}

// PUT 重写PUT
func (group *RouterGroup) PUT(relativePath string, handlers ...HandlerFunc) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.PUT(relativePath, OriginHandlers(handlers...)...),
	)
}

// OPTIONS 重写OPTIONS
func (group *RouterGroup) OPTIONS(relativePath string, handlers ...HandlerFunc) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.OPTIONS(relativePath, OriginHandlers(handlers...)...),
	)
}

// HEAD 重写HEAD
func (group *RouterGroup) HEAD(relativePath string, handlers ...HandlerFunc) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.HEAD(relativePath, OriginHandlers(handlers...)...),
	)
}

// StaticFile 重写StaticFile
func (group *RouterGroup) StaticFile(relativePath, filepath string) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.StaticFile(relativePath, filepath),
	)
}

// Static 重写Static
func (group *RouterGroup) Static(relativePath, root string) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.Static(relativePath, root),
	)
}

// StaticFS 重写StaticFS
func (group *RouterGroup) StaticFS(relativePath string, fs http.FileSystem) IRoutes {
	return group.getEngine().CustomIRoutes(
		group.RouterGroup.StaticFS(relativePath, fs),
	)
}
