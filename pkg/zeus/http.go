package zeus

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	_ "net/http/pprof"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	_errors "github.com/pkg/errors"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
	_gin "gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin/middleware"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin/response"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/metric"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/sentry"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/trafficshaping"
)

const (
	DefaultTrafficShapingQPS         = 1000
	DefaultTrafficShapingConcurrency = 1000

	DefaultMetricsRelativePath = "/metrics"
	DefaultHealthRelativePath  = "/health"
)

// HTTPServer Http服务器
type HTTPServer struct {
	// gin服务引擎
	Engine *_gin.Engine
	// gin简单分组
	SimpleRouterGroup *_gin.RouterGroup
	// 添加外部路由方法
	Router func(*_gin.Engine)
	// 添加外部中间件方法
	Middleware func(*_gin.Engine)
	// 没有找到路由的处理方法
	NoRouteHandler func(*_gin.Context)

	// http服务器
	server *http.Server
	// 服务器名
	name string
	// 配置文件
	config *Config
}

// ShutDown 实现 `framework.ServerInterface`
func (svr *HTTPServer) ShutDown(ctx context.Context) error {
	server := svr.server
	if server == nil {
		return _errors.New("http: no server")
	}

	return _errors.WithStack(server.Shutdown(ctx))
}

// Start 实现 `framework.ServerInterface`
func (svr *HTTPServer) Start(c *Config, svc ServiceInterface) {
	if c.Gin == nil {
		panic("http config is nil")
	}

	svr.name = "HTTP"
	svr.config = c
	svr.setGinEngine()
	svr.setMiddleware()
	svr.setRouter()
	svr.server = &http.Server{
		Addr:    fmt.Sprintf("%s:%d", c.Gin.Endpoint.Address, c.Gin.Endpoint.Port),
		Handler: svr.Engine,
	}

	svc.StartServer(svr.name, func(ctx context.Context) error {
		err := svr.server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
}

// Name 实现 `framework.ServerInterface`
func (svr *HTTPServer) Name() string {
	return svr.name
}

// setMiddleware 设置中间件
func (svr *HTTPServer) setMiddleware() {
	e := svr.Engine
	s := svr.SimpleRouterGroup

	// Gin日志打印
	e.Use(_gin.GetDefaultFormatter(svr.config.Gin))
	s.Use(_gin.GetDefaultFormatter(svr.config.Gin))

	// 链路跟踪
	if !svr.config.DisableTracing {
		e.Use(tracing.ExtractFromUpstream())
		e.Use(tracing.InjectToDownstream())

		s.Use(tracing.ExtractFromUpstream())
		s.Use(tracing.InjectToDownstream())
	}

	// 数据统计
	if !svr.config.DisableMetrics {
		e.Use(metric.PrometheusMiddleware())
		s.Use(metric.PrometheusMiddleware())
	}

	// 请求超时
	if svr.config.Gin.Timeout != 0 {
		e.Use(middleware.TimeoutMiddleware(svr.config.Gin.Timeout))
	}

	// 限流
	if svr.config.EnableTrafficShaping {
		if svr.config.TrafficShapingQPS == 0 {
			svr.config.TrafficShapingQPS = DefaultTrafficShapingQPS
		}
		if svr.config.TrafficShapingConcurrency == 0 {
			svr.config.TrafficShapingConcurrency = DefaultTrafficShapingConcurrency
		}
		e.Use(middleware.TrafficShapingMiddleware([]*trafficshaping.Rule{
			{
				Type:            trafficshaping.QPS,
				ControlBehavior: trafficshaping.Reject,
				Limit:           svr.config.TrafficShapingQPS,
			},
			{
				Type:            trafficshaping.Concurrency,
				ControlBehavior: trafficshaping.Reject,
				Limit:           svr.config.TrafficShapingConcurrency,
			},
		}))
	}

	// 异常捕获
	if !svr.config.DisableCatchPanic {
		e.Use(middleware.CatchPanicMiddleware())
		s.Use(middleware.CatchPanicMiddleware())
	}

	// Sentry异常捕获
	if !svr.config.DisableSentry {
		e.Use(sentry.GinMiddleware(&sentry.GinOption{}))
		s.Use(sentry.GinMiddleware(&sentry.GinOption{}))
	}

	// 自定义中间件
	if svr.Middleware != nil {
		svr.Middleware(e)
	}

	// context变量
	e.Use(middleware.SetDefaultContextValueMiddleware())
	s.Use(middleware.SetDefaultContextValueMiddleware())

	// Sentry系统标签
	if !svr.config.DisableSentry {
		e.Use(sentry.GlobalTagsMiddleware(nil))
		s.Use(sentry.GlobalTagsMiddleware(nil))
	}
}

// setRouter 设置路由
func (svr *HTTPServer) setRouter() {
	e := svr.Engine
	s := svr.SimpleRouterGroup

	// 没有找到路由
	if svr.NoRouteHandler == nil {
		svr.NoRouteHandler = func(c *_gin.Context) {
			response.StandardJSON(c, nil, errcode.NotFound)
		}
	}
	e.NoRoute(svr.NoRouteHandler)

	// 健康检查
	if svr.config.HealthCheckRouter == "" {
		svr.config.HealthCheckRouter = DefaultHealthRelativePath
	}
	s.Any(svr.config.HealthCheckRouter, func(ctx *_gin.Context) {
		response.StandardJSON(ctx, "heath check alive", nil)
	})

	// 数据统计
	if !svr.config.DisableMetrics {
		if svr.config.MetricsRouter == "" {
			svr.config.MetricsRouter = DefaultMetricsRelativePath
		}
		s.GET(svr.config.MetricsRouter, metric.GinMetricsHandler)
	}

	// 自定义路由
	if svr.Router != nil {
		svr.Router(e)
	}
}

// setGinEngine 设置默认引擎
func (svr *HTTPServer) setGinEngine() {
	binding.Validator = _gin.NewV10Validator()

	gin.DefaultWriter = _gin.GetInfoWriter(svr.config.Gin)
	gin.DefaultErrorWriter = _gin.GetErrorWriter(svr.config.Gin)
	gin.DebugPrintRouteFunc = _gin.GetDefaultRouterPrintFunc(svr.config.Gin)
	gin.SetMode(gin.ReleaseMode)

	svr.Engine = _gin.New()
	svr.SimpleRouterGroup = svr.Engine.Group("")
}
