package hbase

import (
	"strings"
	"time"

	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

// Config 配置文件
type Config struct {
	// 连接地址
	Endpoint []string `yaml:"endpoint"`
	// 队列大小
	RpcQueueSize int `yaml:"rpcQueueSize"`
	// zookeeper 根路径
	ZookeeperRoot string `yaml:"zkRoot"`
	// zookeeper 会话时间
	ZookeeperTimeout time.Duration `yaml:"zkTimeout"`
	// zookeeper 超时时间
	RegionLookupTimeout time.Duration `yaml:"regionLookupTimeout"`
	// 读取超时时间
	RegionReadTimeout time.Duration `yaml:"regionReadTimeout"`
	// 用户名
	EffectiveUser string `yaml:"effectiveUser"`
	// 刷新时间
	FlushInterval time.Duration `yaml:"flushInterval"`
	// 编解码目前仅支持：snappy
	CompressionCodec string `yaml:"compressionCodec"`
	// 是否启用 admin client
	EnableAdminClient bool `yaml:"enableAdminClient"`
	// 日志配置
	*render.Config `yaml:",inline"`
}

// GetEndpoint 获取连接地址
func (c *Config) GetEndpoint() string {
	return strings.Join(c.Endpoint, ",")
}
