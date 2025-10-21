package elasticsearch

import (
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

const (
	VersionV6 = "v6"
	VersionV7 = "v7"

	DefaultMaxIdleConn        = 100
	DefaultMaxIdleConnPerHost = 2
	DefaultIdleConnTimeout    = time.Second * 90
)

type DSNConfig struct {
	// 连接地址
	Addresses []string `yaml:"addresses"`
	// 用户名
	UserName string `yaml:"userName"`
	// 密码
	Password string `yaml:"password"`
}

type Config struct {
	// 主dsn配置
	DSN *DSNConfig `yaml:"dsn"`

	// 最大空闲连接
	MaxIdleConn int `yaml:"maxIdleConn"`
	// 每个Host的最大空闲连接
	MaxIdleConnPerHost int `yaml:"maxIdleConnPerHost"`
	// 每个Host的最大连接
	MaxConnPerHost int `yaml:"maxConnPerHost"`
	// 空闲连接超时时间
	IdleConnTimeout ctime.Duration `yaml:"idleConnTimeout"`
	// 是否保持长连接
	DisableKeepAlive bool `yaml:"disableKeepAlive"`

	// 是否不重试
	DisableRetry bool `yaml:"disableRetry"`
	// 是否输出pool metric
	EnableMetrics bool `yaml:"enableMetrics"`
	// 最大重试次数
	MaxRetries int `yaml:"maxRetries"`

	// 禁止打印请求 body
	DisableRequestBody bool `yaml:"disableRequestBody"`
	// 禁止打印响应 body
	DisableResponseBody bool `yaml:"disableResponseBody"`

	// 日志配置
	*render.Config `yaml:",inline"`

	Version string `yaml:"version"`
}
