package gin

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const ZeusPlatform string = "Zeus-Client-IP"

// Engine 自定义引擎
type Engine struct {
	// engine 原始引擎
	engine *gin.Engine
	// Zeus路由组
	RouterGroup
}

// Default 默认自定义引擎
func Default() *Engine {
	return FromEngine(gin.Default())
}

// New 新建自定义引擎
func New() *Engine {
	return FromEngine(gin.New())
}

// FromEngine 从原始引擎创建
func FromEngine(e *gin.Engine) *Engine {
	e.TrustedPlatform = ZeusPlatform
	engine := &Engine{
		engine: e,
	}
	engine.RouterGroup = NewRouterGroup(engine)
	return engine
}

// GetOriginEngine 获取原始引擎
func (engine *Engine) GetOriginEngine() *gin.Engine {
	return engine.engine
}

// Use 重写Use
func (engine *Engine) Use(middleware ...HandlerFunc) IRoutes {
	return engine.CustomIRoutes(
		engine.GetOriginEngine().Use(OriginHandlers(middleware...)...),
	)
}

// NoRoute 重写NoRoute
func (engine *Engine) NoRoute(handlers ...HandlerFunc) {
	engine.GetOriginEngine().NoRoute(OriginHandlers(handlers...)...)
}

// NoMethod 重写NoMethod
func (engine *Engine) NoMethod(handlers ...HandlerFunc) {
	engine.GetOriginEngine().NoMethod(OriginHandlers(handlers...)...)
}

// ServeHTTP 重写ServeHTTP
func (engine *Engine) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	engine.GetOriginEngine().ServeHTTP(w, req)
}

// CustomIRoutes 转换为自定义接口
func (engine *Engine) CustomIRoutes(route gin.IRoutes) IRoutes {
	if v, ok := route.(*gin.Engine); ok {
		return FromEngine(v)
	}
	if v, ok := route.(*gin.RouterGroup); ok {
		return &RouterGroup{
			RouterGroup: v,
			engine:      engine,
		}
	}
	return nil
}
