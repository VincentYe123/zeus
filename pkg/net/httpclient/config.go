package httpclient

import (
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

const (
	// DefaultMaxIdleConns 默认最大idle连接数
	DefaultMaxIdleConns = 100
	// DefaultMaxIdleConnsPerHost 默认每个host最大idle连接数
	DefaultMaxIdleConnsPerHost = 2
	// DefaultIdleConnTimeout 默认idle连接超时时间
	DefaultIdleConnTimeout = time.Second * 90
)

type Config struct {
	// 请求超时时间
	RequestTimeout ctime.Duration `yaml:"requestTimeout"`
	// 是否打印响应body
	ResponseBodyOut bool `yaml:"responseBodyOut"`
	// 是否打印请求body
	RequestBodyOut bool `yaml:"requestBodyOut"`

	// 是否关闭断路器
	DisableBreaker bool `yaml:"disableBreaker"`
	// 断路器断路最小错误比例 [0,1]
	BreakerRate float64 `yaml:"breakerRate"`
	// 断路器断路最小采样数
	BreakerMinSample int `yaml:"breakerMinSample"`

	// 是否关闭链路跟踪
	DisableTracing bool `yaml:"disableTracing"`
	// 是否关闭sentry
	DisableSentry bool `yaml:"disableSentry"`

	// 最大空闲连接
	MaxIdleConns int `yaml:"maxIdleConns"`
	// 每个Host的最大空闲连接
	MaxIdleConnsPerHost int `yaml:"maxIdleConnsPerHost"`
	// 每个Host的最大连接
	MaxConnsPerHost int `yaml:"maxConnsPerHost"`
	// 空闲连接超时时间
	IdleConnTimeout ctime.Duration `yaml:"idleConnTimeout"`
	// 是否保持长连接
	DisableKeepAlives bool `yaml:"disableKeepAlives"`

	// 日志配置
	*render.Config `yaml:",inline"`
}

func (c *Config) clone() *Config {
	cc := &Config{
		RequestTimeout:      c.RequestTimeout,
		ResponseBodyOut:     c.ResponseBodyOut,
		RequestBodyOut:      c.RequestBodyOut,
		DisableBreaker:      c.DisableBreaker,
		BreakerRate:         c.BreakerRate,
		BreakerMinSample:    c.BreakerMinSample,
		DisableTracing:      c.DisableTracing,
		DisableSentry:       c.DisableSentry,
		MaxIdleConns:        c.MaxIdleConns,
		MaxIdleConnsPerHost: c.MaxIdleConnsPerHost,
		MaxConnsPerHost:     c.MaxConnsPerHost,
		IdleConnTimeout:     c.IdleConnTimeout,
		DisableKeepAlives:   c.DisableKeepAlives,
		Config:              c.Config.Clone(),
	}

	return cc
}
