package redlock

import (
	"time"

	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	redis2 "gitlab.qomolo.com/changqing.ye/zeus/pkg/database/redis"
)

// RedLock 客户端
type RedLock struct {
	// 管理工具
	*redsync.Redsync
	// 配置文件
	config *Config
}

// New 新建客户端
func New(c *Config, pools ...*redis2.Rdb) *RedLock {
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

	redPool := make([]redis.Pool, 0)
	for _, v := range pools {
		redPool = append(redPool, goredis.NewPool(v.Client))
	}

	return &RedLock{
		Redsync: redsync.New(redPool...),
		config:  c,
	}
}

// NewMutex 新建分布式锁
func (r *RedLock) NewMutex(name string, options ...redsync.Option) *Mutex {
	options = append(r.getConfigOptions(), options...)

	return &Mutex{
		name:    name,
		Mutex:   r.Redsync.NewMutex(name, options...),
		manager: NewHookManager(r.config.Config),
	}
}

// getConfigOptions 获取配置文件中的锁配置
func (r *RedLock) getConfigOptions() []redsync.Option {
	var options []redsync.Option

	if r.config.ExpiryTime != 0 {
		options = append(options, redsync.WithExpiry(time.Duration(r.config.ExpiryTime)))
	}

	if r.config.Tries != 0 {
		options = append(options, redsync.WithTries(r.config.Tries))
	}

	if r.config.RetryDelay != 0 {
		options = append(options, redsync.WithRetryDelay(time.Duration(r.config.RetryDelay)))
	}

	if r.config.DriftFactor != 0 {
		options = append(options, redsync.WithDriftFactor(r.config.DriftFactor))
	}

	return options
}
