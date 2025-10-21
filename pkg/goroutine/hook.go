package goroutine

import (
	"fmt"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook/logger"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/metric"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/sentry"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"

	"github.com/prometheus/client_golang/prometheus"
)

const (
	_infoFile      = "goroutineInfo.log"
	defaultPattern = "%J{tTUSX}"
)

// NewHookManager 新建钩子管理器
func NewHookManager(renderConfig *render.Config) *hook.Manager {
	return hook.NewManager().
		SetLogger(logger.GetDefaultLogger(renderConfig, patternMap)).
		// goroutine包需要注入前后都打印日志
		RegisterHook(func(hk *hook.Hook) {
			hk.GetLogger().Print(hk.Args())
		}, func(hk *hook.Hook) {
			hk.GetLogger().Print(hk.Args())
		}).
		// goroutine包需要注入前后都增加面包屑
		RegisterHook(func(hk *hook.Hook) {
			args := hk.Args()
			hk.SetContext(
				sentry.AddBreadcrumb(
					hk.Context(),
					&sentry.Breadcrumb{
						Category: "GOROUTINE",
						Data: render.NewPatternResultMap().
							Add(goroutine(args)).
							Add(render.PatternSource(args)).
							Add(render.PatternTime(args)),
					},
				),
			)
		}, func(hk *hook.Hook) {
			args := hk.Args()
			hk.SetContext(
				sentry.AddBreadcrumb(
					hk.Context(),
					&sentry.Breadcrumb{
						Category: "GOROUTINE",
						Data: render.NewPatternResultMap().
							Add(goroutine(args)).
							Add(render.PatternSource(args)).
							Add(render.PatternTime(args)),
					},
				),
			)
		}).
		RegisterHook(func(hk *hook.Hook) {
			args := hk.Args()

			metric.GoroutineRequestTotal.With(
				prometheus.Labels{
					"web_url":    render.PatternWebURL(args).StringValue(),
					"web_method": render.PatternWebMethod(args).StringValue(),
					"group_name": groupName(args).StringValue(),
				},
			).Inc()
		}, func(hk *hook.Hook) {
			args := hk.Args()

			metric.GoroutineRequestDurationSummary.With(
				prometheus.Labels{
					"group_name": groupName(args).StringValue(),
					"state":      state(args).StringValue(),
				},
			).Observe(render.PatternDuration(args).Float64Value())

			metric.GoroutineResponseTotal.With(
				prometheus.Labels{
					"web_url":    render.PatternWebURL(args).StringValue(),
					"web_method": render.PatternWebMethod(args).StringValue(),
					"group_name": groupName(args).StringValue(),
					"state":      state(args).StringValue(),
				},
			).Inc()
		}).
		RegisterTracingHook(func(hk *hook.Hook) (string, tracing.ComponentType) {
			return fmt.Sprintf("%s%s", tracing.SpanPrefixGoroutine, goroutineName(hk.Args()).StringValue()),
				tracing.ComponentTypeGoroutine
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			span.SetAttributes(attribute.String(tracing.TagGoMode, mode(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagGoGroup, groupName(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagGoGoroutine, goroutineName(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagUUID, render.PatternUUID(args).StringValue()))
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			if err := render.PatternError(args).StringValue(); err != "" {
				span.SetStatus(codes.Error, err)
			}
		})
}

// 渲染模版
var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	"X": goroutine,
	"a": state,
	"N": groupName,
	"n": goroutineName,
	"I": groupID,
	"i": goroutineID,
	"x": extra,
	"m": mode,
}, render.CommonPatternMap)

// 汇总的goroutine参数
func goroutine(args render.PatternArgs) render.PatternResult {
	return render.AggregatePatternFunc("goroutine", []render.PatternFunc{
		state, groupName, groupID, goroutineID,
		goroutineName, extra, mode,
		render.PatternSpanID,
	})(args)
}

// 协程状态
func state(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("state", args["state"])
}

// 协程组名
func groupName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("group_name", args["group_name"])
}

// 协程组id
func groupID(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("group_id", args["group_id"])
}

// 协程名
func goroutineName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("goroutine_name", args["goroutine_name"])
}

// 协程id
func goroutineID(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("goroutine_id", args["goroutine_id"])
}

// 额外参数，如报错信息
func extra(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("extra", args.GetOrDefault("extra", ""))
}

// 协程组模式
func mode(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("mode", args["mode"])
}
