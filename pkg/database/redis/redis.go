package redis

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/metric"

	"github.com/pkg/errors"
)

type Rdb struct {
	// 连接池
	*redis.Client
	// 配置文件
	config *Config
	// 结束标记位
	done chan bool
}

// NewRedis 新建redis客户端
func NewRedis(cfg *Config) *Rdb {
	if cfg == nil {
		panic("redis config is nil")
	}

	if cfg.Endpoint == nil {
		panic("redis must be set addr")
	}

	if cfg.Config == nil {
		cfg.Config = &render.Config{}
	}

	if cfg.Config.StdoutPattern == "" {
		cfg.Config.StdoutPattern = defaultPattern
	}

	if cfg.Config.OutPattern == "" {
		cfg.Config.OutPattern = defaultPattern
	}

	if cfg.Config.OutFile == "" {
		cfg.Config.OutFile = _infoFile
	}

	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = ctime.Duration(DefaultConnectTimeout)
	}

	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = ctime.Duration(DefaultReadTimeout)
	}

	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = ctime.Duration(DefaultWriteTimeout)
	}

	if cfg.MetricsInterval == 0 {
		cfg.MetricsInterval = ctime.Duration(DefaultMetricsInterval)
	}

	if cfg.WaitTimeout == 0 {
		cfg.WaitTimeout = ctime.Duration(DefaultWaitTimeout)
	}

	rdb := &Rdb{
		Client: redis.NewClient(&redis.Options{
			Addr:     cfg.GetEndpoint(),
			Password: cfg.Auth,
			DB:       cfg.DB,

			PoolSize:        cfg.Active,
			MaxIdleConns:    cfg.Idle,
			DialTimeout:     time.Duration(cfg.ConnectTimeout),
			ReadTimeout:     time.Duration(cfg.ReadTimeout),
			WriteTimeout:    time.Duration(cfg.WriteTimeout),
			ConnMaxIdleTime: time.Duration(cfg.IdleTimeout),
			PoolTimeout:     time.Duration(cfg.WaitTimeout),
		}),
		config: cfg,
		done:   make(chan bool),
	}

	err := rdb.Ping(context.Background()).Err()
	if err != nil {
		panic(errors.Wrap(err, "redis health check error"))
	}

	rdb.initMetricCollector()
	RegisterCustomCallbacks(rdb.Client, NewHookManager(cfg))

	return rdb
}

// Close 关闭连接
func (p *Rdb) Close() (err error) {
	close(p.done)

	err = p.Client.Close()
	if err != nil {
		err = errors.WithStack(err)
	}

	return
}

// initMetricCollector 初始化数据采集器
func (p *Rdb) initMetricCollector() {
	args := make(render.PatternArgs)
	args["endpoint"] = p.config.GetEndpoint()

	t := time.NewTicker(time.Duration(p.config.MetricsInterval))
	go func() {
		for {
			select {
			case <-p.done:
				return
			case <-t.C:
				// 建连，刷新连接池数据
				err := p.Ping(context.Background()).Err()
				if err != nil {
					break
				}

				s := p.PoolStats()
				metric.RedisPoolActiveCount.With(
					prometheus.Labels{
						"endpoint": endpoint(args).StringValue(),
					},
				).Set(float64(s.TotalConns))
				metric.RedisPoolIdleCount.With(
					prometheus.Labels{
						"endpoint": endpoint(args).StringValue(),
					},
				).Set(float64(s.IdleConns))
			}
		}
	}()
}
