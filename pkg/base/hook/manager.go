package hook

import (
	"context"
	"sync"

	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook/logger"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/sentry"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

// Manager 钩子管理器
type Manager struct {
	// 前置方法链
	preChain []HandlerFunc
	// 后置方法链
	afterChain []HandlerFunc
	// 日志记录器
	logger logger.Logger
	// 参数字典
	args *sync.Map
}

// NewManager 新建管理器
func NewManager() *Manager {
	manager := &Manager{
		preChain:   []HandlerFunc{},
		afterChain: []HandlerFunc{},
		args:       new(sync.Map),
	}
	return manager
}

// AddArg 增加参数
func (m *Manager) AddArg(key string, value interface{}) *Manager {
	m.args.Store(key, value)
	return m
}

// RegisterPreHook 注册前置钩子
func (m *Manager) RegisterPreHook(preHook HandlerFunc) *Manager {
	m.preChain = append(m.preChain, preHook)
	return m
}

// RegisterAfterHook 注册后置钩子
func (m *Manager) RegisterAfterHook(afterHook HandlerFunc) *Manager {
	m.afterChain = append(m.afterChain, afterHook)
	return m
}

// RegisterSentryBreadCrumbHook 注册sentry面包屑钩子
func (m *Manager) RegisterSentryBreadCrumbHook(getBreadcrumb func(hk *Hook) *sentry.Breadcrumb) *Manager {
	m.RegisterAfterHook(func(hk *Hook) {
		hk.SetContext(sentry.AddBreadcrumb(hk.Context(), getBreadcrumb(hk)))
	})
	return m
}

// RegisterHook 注册钩子
func (m *Manager) RegisterHook(preHook, afterHook HandlerFunc) *Manager {
	m.RegisterPreHook(preHook)
	m.RegisterAfterHook(afterHook)
	return m
}

// RegisterTracingHook 注册链路跟踪钩子
func (m *Manager) RegisterTracingHook(
	getSpanInfoFunc func(hk *Hook) (name string, t tracing.ComponentType),
	preFunc func(hk *Hook, span oteltrace.Span),
	afterFunc func(hk *Hook, span oteltrace.Span),
) *Manager {
	m.RegisterHook(func(hk *Hook) {
		name, componentType := getSpanInfoFunc(hk)
		if name == "" {
			return
		}
		// 不支持该类型
		if !tracing.IsSupport(componentType) {
			return
		}

		_, err := tracing.GetCurrentSpanFromContext(hk.Context())
		if err != nil {
			return
		}

		_, span := tracing.GetGlobalTracer().Span(hk.Context(), name)
		span.SetAttributes(attribute.String(tracing.TagComponentType, string(componentType)))
		preFunc(hk, span)
		hk.span = span
		hk.AddArg(render.TraceSpanKey, span)
	}, func(hk *Hook) {
		name, componentType := getSpanInfoFunc(hk)
		if name == "" {
			return
		}
		// 不支持该类型
		if !tracing.IsSupport(componentType) {
			return
		}

		span := hk.span
		if span == nil {
			return
		}
		defer span.End()

		afterFunc(hk, span)
	})
	return m
}

// RegisterLogHook 注册日志钩子
// todo: 公共打印组件聚合，tracing id & span id
func (m *Manager) RegisterLogHook(logConfig *render.Config, patternMap map[string]render.PatternFunc) *Manager {
	// 避免重复注册
	if m.logger != nil {
		panic("already register log handler")
	}

	m.SetLogger(logger.GetDefaultLogger(logConfig, patternMap))
	m.RegisterAfterHook(func(hook *Hook) {
		hook.logger.Print(hook.args)
	})

	return m
}

// SetLogger 设置日志记录器
func (m *Manager) SetLogger(l logger.Logger) *Manager {
	m.logger = l
	return m
}

// GetLogger 获取日志记录器
func (m *Manager) GetLogger() logger.Logger {
	return m.logger
}

// Close 关闭
func (m *Manager) Close() {
	if m.logger != nil {
		m.logger.Close()
	}
}

// CreateHook 创建钩子
// 注意：不允许多线程操作同一hook
func (m *Manager) CreateHook(ctx context.Context) *Hook {
	// 拷贝
	args := make(map[string]interface{})
	m.args.Range(func(key, value interface{}) bool {
		args[key.(string)] = value
		return true
	})

	return &Hook{
		preChain:   m.preChain,
		afterChain: m.afterChain,
		logger:     m.logger,
		args:       args,
		ctx:        ctx,
	}
}
