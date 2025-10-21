package redlock

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redsync/redsync/v4"
	"github.com/pkg/errors"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/runtime"
)

const (
	StateSuccess = "success"
	StateFail    = "fail"
)

// 分布式锁
type Mutex struct {
	// 分布式锁
	*redsync.Mutex
	// 钩子管理器
	manager *hook.Manager
	// key名
	name string
}

// 锁
func (m *Mutex) Lock(ctx context.Context) error {
	hk := m.before(ctx, "LOCK")
	e := m.Mutex.LockContext(ctx)
	m.after(hk, e)

	return e
}

// 解锁
func (m *Mutex) Unlock(ctx context.Context) bool {
	hk := m.before(ctx, "UNLOCK")
	result, err := m.Mutex.UnlockContext(ctx)
	if !result {
		err = errors.New(fmt.Sprintf("unlock fail: %s", err.Error()))
	}
	m.after(hk, err)

	return result
}

// 延长锁的时间
func (m *Mutex) Extend(ctx context.Context) bool {
	hk := m.before(ctx, "EXTEND")
	result, err := m.Mutex.ExtendContext(ctx)
	if !result {
		err = errors.New(fmt.Sprintf("extend fail: %s", err.Error()))
	}
	m.after(hk, err)

	return result
}

// 操作前注入
func (m *Mutex) before(ctx context.Context, commandName string) *hook.Hook {
	hk := m.manager.CreateHook(ctx).
		AddArg(render.StartTimeArgKey, time.Now()).
		AddArg(render.SourceArgKey, runtime.GetDefaultFilterCallers()).
		AddArg("mutex_name", m.name).
		AddArg("command_name", commandName).
		ProcessPreHook()

	return hk
}

// 操作后注入
func (m *Mutex) after(hk *hook.Hook, err error) {
	var state string
	if err != nil {
		state = StateFail
	} else {
		state = StateSuccess
	}
	endTime := time.Now()
	duration := endTime.Sub(hk.Arg(render.StartTimeArgKey).(time.Time))

	hk.AddArg(render.TitleKey, "REDLOCK").
		AddArg(render.EndTimeArgKey, endTime).
		AddArg(render.DurationArgKey, duration).
		AddArg("state", state).
		AddArg(render.ErrorArgKey, err).
		ProcessAfterHook()
}
