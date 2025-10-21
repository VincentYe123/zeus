package redis

import (
	"context"
	"net"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/runtime"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/metric"
)

// 自定义回调
type zeusCallBack struct {
	// 钩子管理器
	manager *hook.Manager
}

func (c *zeusCallBack) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		metric.RedisPoolDialedTotal.With(
			prometheus.Labels{
				"endpoint": endpoint(c.manager.CreateHook(ctx).Args()).StringValue(),
			},
		).Inc()

		return next(ctx, network, addr)
	}
}

func (c *zeusCallBack) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		if cmd.Name() == "ping" {
			return nil
		}

		hk := c.before(ctx, cmd.Name(), cmd.Args())
		err := next(ctx, cmd)
		c.after(hk, err)
		return err
	}
}

func (c *zeusCallBack) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		hks := make([]*hook.Hook, len(cmds))
		for idx, cmd := range cmds {
			hks[idx] = c.before(ctx, "pipeline::"+cmd.Name(), cmd.Args())
		}

		err := next(ctx, cmds)
		for _, hk := range hks {
			c.after(hk, err)
		}

		return err
	}
}

// 新建自定义回调
func newZeusCallbacks(manager *hook.Manager) *zeusCallBack {
	return &zeusCallBack{
		manager: manager,
	}
}

// RegisterCustomCallbacks 注册自定义回调
func RegisterCustomCallbacks(client *redis.Client, manager *hook.Manager) {
	client.AddHook(newZeusCallbacks(manager))
}

// 操作前注入
func (c *zeusCallBack) before(ctx context.Context, commandName string, commandArgs []interface{}) *hook.Hook {
	return c.manager.CreateHook(ctx).
		AddArg(render.StartTimeArgKey, time.Now()).
		AddArg(render.SourceArgKey, runtime.GetDefaultFilterCallers()).
		AddArg("command_name", commandName).
		AddArg("command_args", commandArgs).
		ProcessPreHook()
}

// 操作后注入
func (c *zeusCallBack) after(hk *hook.Hook, err error) {
	endTime := time.Now()
	duration := endTime.Sub(hk.Arg(render.StartTimeArgKey).(time.Time))

	hk.AddArg(render.TitleKey, "REDIS").
		AddArg(render.EndTimeArgKey, endTime).
		AddArg(render.DurationArgKey, duration).
		AddArg(render.ErrorArgKey, err).
		ProcessAfterHook()
}
