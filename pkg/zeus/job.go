package zeus

import (
	"context"

	"github.com/pkg/errors"
)

// JobServer 任务服务器
type JobServer struct {
	// 任务名
	name string
	// 配置文件
	config *Config
	// 任务函数
	job func(ctx context.Context) error
}

// ShutDown 实现 `framework.ServerInterface`
func (svr *JobServer) ShutDown(ctx context.Context) (err error) {
	return nil
}

// Start 实现 `framework.ServerInterface`
func (svr *JobServer) Start(c *Config, svc ServiceInterface) {
	svr.config = c
	if svr.job == nil {
		panic(errors.New("cron job is nil"))
	}

	svc.StartServer(svr.name, svr.job)
}

// Name 实现 `framework.ServerInterface`
func (svr *JobServer) Name() string {
	return svr.name
}

// SetJob 设置任务函数
func (svr *JobServer) SetJob(name string, job func(ctx context.Context) error) {
	svr.name = name
	svr.job = job
}
