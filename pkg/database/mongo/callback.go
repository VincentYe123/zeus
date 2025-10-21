package mongo

import (
	"context"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/pkg/errors"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/runtime"
	"go.mongodb.org/mongo-driver/event"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// 自定义回调
type zeusCallBack struct {
	// 钩子管理器
	manager *hook.Manager
	// hook字典
	hooks *sync.Map
}

// 操作前注入
func (c *zeusCallBack) started(ctx context.Context, event *event.CommandStartedEvent) {
	if event.CommandName == "ping" || event.CommandName == "endSessions" {
		return
	}

	collectionName := "unknown"
	commandStr := event.Command.String()
	index := strings.Index(commandStr, ":")
	if index != -1 {
		commaIndex := strings.Index(commandStr[index:], ",")
		if commaIndex != -1 {
			subStr := strings.TrimSpace(commandStr[index+1 : index+commaIndex])
			if regexp.MustCompile(`^"[a-zA-Z]`).MatchString(subStr) {
				collectionName = strings.Trim(subStr, "\"")
			}
		}
	}

	hk := c.before(ctx, event.CommandName, event.DatabaseName, collectionName, event.Command.String())
	c.hooks.Store(event.RequestID, hk)
}

// 操作成功后注入
func (c *zeusCallBack) succeeded(_ context.Context, event *event.CommandSucceededEvent) {
	hk, ok := c.hooks.Load(event.RequestID)
	if !ok {
		return
	}

	c.after(hk.(*hook.Hook), nil)
	c.hooks.Delete(event.RequestID)
}

// 操作失败后注入
func (c *zeusCallBack) failed(_ context.Context, event *event.CommandFailedEvent) {
	hk, ok := c.hooks.Load(event.RequestID)
	if !ok {
		return
	}

	c.after(hk.(*hook.Hook), errors.New(event.Failure))
	c.hooks.Delete(event.RequestID)
}

// 新建自定义回调
func newZeusCallbacks(manager *hook.Manager) *zeusCallBack {
	return &zeusCallBack{
		manager: manager,
		hooks:   new(sync.Map),
	}
}

// RegisterCustomCallbacks 注册自定义回调
func RegisterCustomCallbacks(opt *options.ClientOptions, manager *hook.Manager) {
	c := newZeusCallbacks(manager)
	opt.SetMonitor(&event.CommandMonitor{
		Started:   c.started,
		Failed:    c.failed,
		Succeeded: c.succeeded,
	})
}

// 操作前注入
func (c *zeusCallBack) before(ctx context.Context, funcName, dbName, collectionName, command string) *hook.Hook {
	return c.manager.CreateHook(ctx).
		AddArg(render.StartTimeArgKey, time.Now()).
		AddArg(render.SourceArgKey, runtime.GetDefaultFilterCallers()).
		AddArg("func_name", funcName).
		AddArg("db_name", dbName).
		AddArg("collection_name", collectionName).
		AddArg("command", command).
		ProcessPreHook()
}

// 操作后注入
func (c *zeusCallBack) after(hk *hook.Hook, err error) {
	endTime := time.Now()
	duration := endTime.Sub(hk.Arg(render.StartTimeArgKey).(time.Time))

	hk.AddArg(render.TitleKey, "MONGO").
		AddArg(render.EndTimeArgKey, endTime).
		AddArg(render.DurationArgKey, duration).
		AddArg(render.ErrorArgKey, err).
		ProcessAfterHook()
}
