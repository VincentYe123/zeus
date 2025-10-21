package zeus

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	_gin "gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/metric"

	"github.com/gin-gonic/gin"
	_errors "github.com/pkg/errors"

	_ "net/http/pprof"
)

const (
	// DefaultMetricsPort 规定metric端口，以便采集
	DefaultMetricsPort = 8088
)

// MetricsServer 任务服务器
type MetricsServer struct {
	// 配置文件
	config *Config

	// gin服务引擎
	Engine *_gin.Engine

	// http服务器
	server *http.Server
}

// ShutDown 实现 `framework.ServerInterface`
func (svr *MetricsServer) ShutDown(ctx context.Context) (err error) {
	server := svr.server
	if server == nil {
		return _errors.New("metrics: no server")
	}

	return _errors.WithStack(server.Shutdown(ctx))
}

// Start 实现 `framework.ServerInterface`
func (svr *MetricsServer) Start(c *Config, svc ServiceInterface) {
	svr.config = c

	gin.SetMode(gin.ReleaseMode)
	svr.Engine = _gin.New()
	if svr.config.MetricsRouter == "" {
		svr.config.MetricsRouter = DefaultMetricsRelativePath
	}
	svr.Engine.GET(svr.config.MetricsRouter, metric.GinMetricsHandler)

	port := svr.config.MetricsPort
	if port == 0 {
		port = DefaultMetricsPort
	}
	svr.server = &http.Server{
		Addr:    fmt.Sprintf("0.0.0.0:%d", port),
		Handler: svr.Engine,
	}

	// 单独开协程，避免阻塞其他server
	go func() {
		err := svr.server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			panic(_errors.Errorf("metrics server error:%s", err))
		}
	}()
}

// Name 实现 `framework.ServerInterface`
func (svr *MetricsServer) Name() string {
	return "metrics"
}
