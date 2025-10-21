package zeus

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	_errors "github.com/pkg/errors"

	_ "net/http/pprof"
)

const (
	// DefaultPProfPort 规定pprof端口，以便采集
	DefaultPProfPort = 8089
)

// PProfServer 任务服务器
type PProfServer struct {
	// 配置文件
	config *Config

	// http服务器
	server *http.Server
}

// ShutDown 实现 `framework.ServerInterface`
func (svr *PProfServer) ShutDown(ctx context.Context) (err error) {
	server := svr.server
	if server == nil {
		return _errors.New("pprof: no server")
	}

	return _errors.WithStack(server.Shutdown(ctx))
}

// Start 实现 `framework.ServerInterface`
func (svr *PProfServer) Start(c *Config, svc ServiceInterface) {
	svr.config = c

	port := svr.config.PProfPort
	if port == 0 {
		port = DefaultPProfPort
	}
	svr.server = &http.Server{
		Addr: fmt.Sprintf("0.0.0.0:%d", port),
	}

	// 单独开协程，避免阻塞其他server
	go func() {
		err := svr.server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			panic(_errors.Errorf("pprof server error:%s", err))
		}
	}()
}

// Name 实现 `framework.ServerInterface`
func (svr *PProfServer) Name() string {
	return "pprof"
}
