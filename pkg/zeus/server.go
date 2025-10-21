package zeus

import "context"

// ServerInterface 服务器接口
type ServerInterface interface {
	// Start 启动服务器
	Start(*Config, ServiceInterface)
	// Name 服务器名称
	Name() string
	// ShutDown 关闭服务器
	ShutDown(context.Context) (err error)
}
