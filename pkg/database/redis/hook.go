package redis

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
	_infoFile = "redisInfo.log"

	defaultPattern = "%J{tseUSX}"
)

// NewHookManager 新建钩子管理器
func NewHookManager(c *Config) *hook.Manager {
	return hook.NewManager().
		AddArg("endpoint", c.GetEndpoint()).
		RegisterLogHook(c.Config, patternMap).
		RegisterHook(func(hk *hook.Hook) {
			args := hk.Args()
			if commandName(args).StringValue() == "" {
				return
			}

			metric.RedisRequestTotal.With(
				prometheus.Labels{
					"web_url":    render.PatternWebURL(args).StringValue(),
					"web_method": render.PatternWebMethod(args).StringValue(),
					"endpoint":   endpoint(args).StringValue(),
				},
			).Inc()
		}, func(hk *hook.Hook) {
			args := hk.Args()
			if commandName(args).StringValue() == "" {
				return
			}

			metric.RedisRequestDurationSummary.With(
				prometheus.Labels{
					"endpoint": endpoint(args).StringValue(),
				},
			).Observe(render.PatternDuration(args).Float64Value())
		}).
		RegisterTracingHook(func(hk *hook.Hook) (string, tracing.ComponentType) {
			args := hk.Args()
			if commandName(args).StringValue() == "" {
				return "", tracing.ComponentTypeRedis
			}

			return fmt.Sprintf("%s%s", tracing.SpanPrefixRedis, commandName(args).StringValue()),
				tracing.ComponentTypeRedis
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			span.SetAttributes(semconv.DBSystemRedis)
			span.SetAttributes(semconv.DBConnectionString(endpoint(args).StringValue()))
			span.SetAttributes(semconv.DBOperation(commandName(args).StringValue()))
			span.SetAttributes(semconv.DBStatement(fmt.Sprint(commandArgs(args))))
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
				Category: "REDIS",
				Data: render.NewPatternResultMap().
					Add(redisExtra(args)).
					Add(render.PatternSource(args)).
					Add(render.PatternStartTime(args)).
					Add(render.PatternEndTime(args)),
			}
		})
}

// 渲染模版
var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	"X": redisExtra,
	"n": commandName,
	"a": commandArgs,
	"i": endpoint,
}, render.CommonPatternMap)

// 汇总的redis参数
func redisExtra(args render.PatternArgs) render.PatternResult {
	return render.AggregatePatternFunc("redis", []render.PatternFunc{
		endpoint, commandName, commandArgs,
		render.PatternDuration, render.PatternSpanID,
	})(args)
}

// Redis 连接地址
func endpoint(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("endpoint", args["endpoint"])
}

// 操作指令名
func commandName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("command_name", args["command_name"])
}

// 操作指令参数
func commandArgs(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("command_args", args["command_args"])
}
