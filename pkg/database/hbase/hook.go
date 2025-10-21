package hbase

import (
	"fmt"

	"github.com/prometheus/client_golang/prometheus"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/metric"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/sentry"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.19.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

const (
	_infoFile = "hbaseInfo.log"

	defaultPattern = "%J{tseUSX}"
)

// NewHookManager 新建钩子管理器
func NewHookManager(cfg *Config) *hook.Manager {
	return hook.NewManager().
		AddArg("endpoint", cfg.GetEndpoint()).
		RegisterLogHook(cfg.Config, patternMap).
		RegisterHook(func(hk *hook.Hook) {
			args := hk.Args()
			if operation(args).StringValue() == "" {
				return
			}

			metric.HbaseRequestTotal.With(
				prometheus.Labels{
					"web_url":    render.PatternWebURL(args).StringValue(),
					"web_method": render.PatternWebMethod(args).StringValue(),
					"endpoint":   endpoint(args).StringValue(),
					"operation":  operation(args).StringValue(),
				},
			).Inc()
		}, func(hk *hook.Hook) {
			args := hk.Args()
			if operation(args).StringValue() == "" {
				return
			}

			metric.HbaseRequestDurationSummary.With(
				prometheus.Labels{
					"endpoint":  endpoint(args).StringValue(),
					"operation": operation(args).StringValue(),
					"table":     table(args).StringValue(),
				},
			).Observe(render.PatternDuration(args).Float64Value())
		}).
		RegisterTracingHook(func(hk *hook.Hook) (string, tracing.ComponentType) {
			args := hk.Args()
			if operation(args).StringValue() == "" {
				return "", tracing.ComponentTypeHbase
			}

			return fmt.Sprintf("%s%s", tracing.SpanPrefixHbase, operation(args).StringValue()),
				tracing.ComponentTypeHbase
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			span.SetAttributes(semconv.DBSystemHBase)
			span.SetAttributes(semconv.DBConnectionString(endpoint(args).StringValue()))
			span.SetAttributes(semconv.DBOperation(operation(args).StringValue()))
			span.SetAttributes(semconv.DBStatement(statement(args).StringValue()))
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
				Category: "HBASE",
				Data: render.NewPatternResultMap().
					Add(hbaseExtra(args)).
					Add(render.PatternSource(args)).
					Add(render.PatternStartTime(args)).
					Add(render.PatternEndTime(args)),
			}
		})
}

// 渲染模版
var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	"X": hbaseExtra,
	"o": operation,
	"n": statement,
	"v": values,
	"i": endpoint,
}, render.CommonPatternMap)

// 汇总参数
func hbaseExtra(args render.PatternArgs) render.PatternResult {
	return render.AggregatePatternFunc("hbase", []render.PatternFunc{
		endpoint, operation, statement, values,
		render.PatternDuration, render.PatternSpanID,
	})(args)
}

// 连接地址
func endpoint(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("endpoint", args["endpoint"])
}

// 操作指令名
func operation(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("operation", args["operation"])
}

func statement(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("statement", args["statement"])
}

func table(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("table", args["table"])
}

func values(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("values", args["values"])
}
