package httpclient

import (
	"context"
	"net"
	"net/http"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/circuitbreaker"
)

var defaultNetDialer = &net.Dialer{
	Timeout:   30 * time.Second,
	KeepAlive: 30 * time.Second,
}

const (
	defaultTLSHandshakeTimeout   = 10 * time.Second
	defaultExpectContinueTimeout = 1 * time.Second
)

// Client 客户端
type Client struct {
	// 配置文件
	conf *Config
	// 钩子管理器
	manager *hook.Manager
	// 断路器组
	breakerGroup *circuitbreaker.BreakerGroup
	// 全局上下文
	globalContext context.Context
	// 全局上下文取消函数
	globalCancelFunc context.CancelFunc
	// 实际客户端
	client *http.Client
}

// Open 打开http客户端
func Open(c *Config) (*Client, error) {
	if c.BreakerMinSample == 0 {
		c.BreakerMinSample = 10
	}
	if c.BreakerRate == 0.0 {
		c.BreakerRate = 0.5
	}
	if c.MaxIdleConns == 0 {
		c.MaxIdleConns = DefaultMaxIdleConns
	}
	if c.MaxIdleConnsPerHost == 0 {
		c.MaxIdleConnsPerHost = DefaultMaxIdleConnsPerHost
	}
	if c.IdleConnTimeout == 0 {
		c.IdleConnTimeout = ctime.Duration(DefaultIdleConnTimeout)
	}
	if c.Config == nil {
		c.Config = &render.Config{}
	}
	if c.Config.StdoutPattern == "" {
		c.Config.StdoutPattern = defaultPattern
	}
	if c.Config.OutPattern == "" {
		c.Config.OutPattern = defaultPattern
	}
	if c.Config.OutFile == "" {
		c.Config.OutFile = _infoFile
	}

	client := new(Client)
	client.conf = c
	client.manager = NewHookManager().RegisterLogHook(c.Config, patternMap)
	client.breakerGroup = circuitbreaker.NewBreakerGroup()
	client.globalContext, client.globalCancelFunc = context.WithCancel(context.Background())
	client.client = &http.Client{
		Timeout: time.Duration(c.RequestTimeout),
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           defaultNetDialer.DialContext,
			DisableKeepAlives:     c.DisableKeepAlives,
			MaxIdleConns:          c.MaxIdleConns,
			MaxIdleConnsPerHost:   c.MaxIdleConnsPerHost,
			MaxConnsPerHost:       c.MaxConnsPerHost,
			IdleConnTimeout:       time.Duration(c.IdleConnTimeout),
			TLSHandshakeTimeout:   defaultTLSHandshakeTimeout,
			ExpectContinueTimeout: defaultExpectContinueTimeout,
		},
	}

	return client, nil
}

// Clone 克隆客户端
func (c *Client) Clone(options ...CloneOption) *Client {
	cc := &Client{
		conf:             c.conf.clone(),
		manager:          c.manager,
		breakerGroup:     c.breakerGroup.Clone(),
		globalContext:    c.globalContext,
		globalCancelFunc: c.globalCancelFunc,
		client: &http.Client{
			Timeout: time.Duration(c.conf.RequestTimeout),
			Transport: &http.Transport{
				Proxy:                 http.ProxyFromEnvironment,
				DialContext:           defaultNetDialer.DialContext,
				DisableKeepAlives:     c.conf.DisableKeepAlives,
				MaxIdleConns:          c.conf.MaxIdleConns,
				MaxIdleConnsPerHost:   c.conf.MaxIdleConnsPerHost,
				MaxConnsPerHost:       c.conf.MaxConnsPerHost,
				IdleConnTimeout:       time.Duration(c.conf.IdleConnTimeout),
				TLSHandshakeTimeout:   defaultTLSHandshakeTimeout,
				ExpectContinueTimeout: defaultExpectContinueTimeout,
			},
		},
	}

	for _, o := range options {
		o.Apply(cc)
	}
	return cc
}

// CheckRedirect 设置重定向函数
func (c *Client) CheckRedirect(f func(req *http.Request, via []*http.Request) error) *Client {
	c.client.CheckRedirect = f
	return c
}

// Client 设置原始Client
func (c *Client) Client(client *http.Client) *Client {
	c.client = client
	return c
}

// GetClient 获取原始Client
func (c *Client) GetClient() *http.Client {
	return c.client
}

// Breaker 设置不同域名的断路器
func (c *Client) Breaker(host string, breaker *circuitbreaker.Breaker) *Client {
	c.breakerGroup.Add(host, breaker)
	return c
}

// Builder 创建构建器
func (c *Client) Builder() *Span {
	return NewSpan(c)
}

// 关闭当前客户端
func (c *Client) Close() error {
	c.globalCancelFunc()
	c.manager.Close()
	return nil
}
