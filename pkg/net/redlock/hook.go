package redlock

import (
	"fmt"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/metric"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/sentry"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.19.0"
	oteltrace "go.opentelemetry.io/otel/trace"

	"github.com/prometheus/client_golang/prometheus"
)

const (
	_infoFile = "redlockInfo.log"

	defaultPattern = "%J{tseUSX}"
)

// NewHookManager 新建钩子管理器
func NewHookManager(renderConfig *render.Config) *hook.Manager {
	return hook.NewManager().
		RegisterLogHook(renderConfig, patternMap).
		RegisterPreHook(func(hk *hook.Hook) {
			args := hk.Args()

			metric.RedlockRequestTotal.With(
				prometheus.Labels{
					"web_url":    render.PatternWebURL(args).StringValue(),
					"web_method": render.PatternWebMethod(args).StringValue(),
				},
			).Inc()
		}).
		RegisterTracingHook(func(hk *hook.Hook) (string, tracing.ComponentType) {
			return fmt.Sprintf("%s%s", tracing.SpanPrefixRedlock, mutexName(hk.Args()).StringValue()),
				tracing.ComponentTypeRedlock
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			span.SetAttributes(semconv.DBSystemKey.String("redlock"))
			span.SetAttributes(semconv.DBOperation(commandName(args).StringValue()))
			span.SetAttributes(semconv.DBStatement(mutexName(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagUUID, render.PatternUUID(args).StringValue()))
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			if err := render.PatternError(args).StringValue(); err != "" {
				span.SetStatus(codes.Error, err)
			}
		}).
		RegisterSentryBreadCrumbHook(func(hk *hook.Hook) *sentry.Breadcrumb {
			args := hk.Args()
			return &sentry.Breadcrumb{
				Category: "REDLOCK",
				Data: render.NewPatternResultMap().
					Add(redlockExtra(args)).
					Add(render.PatternSource(args)).
					Add(render.PatternStartTime(args)).
					Add(render.PatternEndTime(args)),
			}
		})
}

// 渲染模版
var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	"X": redlockExtra,
	"a": state,
	"N": mutexName,
	"n": commandName,
}, render.CommonPatternMap)

// 汇总的redlock参数
func redlockExtra(args render.PatternArgs) render.PatternResult {
	return render.AggregatePatternFunc("redlock", []render.PatternFunc{
		mutexName, commandName, state, render.PatternDuration,
		render.PatternSpanID,
	})(args)
}

// 锁名称
func mutexName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("mutex_name", args["mutex_name"])
}

// 操作名称
func commandName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("command_name", args["command_name"])
}

// 状态
func state(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("state", args["state"])
}
