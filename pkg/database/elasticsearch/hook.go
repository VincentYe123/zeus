package elasticsearch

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
	_infoFile = "esInfo.log"

	defaultPattern = "%J{tseUSX}"
)

// NewHookManager 新建钩子管理器
func NewHookManager(renderConfig *render.Config) *hook.Manager {
	return hook.NewManager().
		RegisterLogHook(renderConfig, patternMap).
		RegisterHook(func(hk *hook.Hook) {
			args := hk.Args()

			metric.ESRequestTotal.With(
				prometheus.Labels{
					"web_url":    render.PatternWebURL(args).StringValue(),
					"web_method": render.PatternWebMethod(args).StringValue(),
				},
			).Inc()
		}, func(hk *hook.Hook) {
			args := hk.Args()

			metric.ESRequestDurationSummary.With(
				prometheus.Labels{
					"endpoint": endpoint(args).StringValue(),
				},
			).Observe(render.PatternDuration(args).Float64Value())
		}).
		RegisterTracingHook(func(hk *hook.Hook) (string, tracing.ComponentType) {
			return fmt.Sprintf("%s%s", tracing.SpanPrefixES, method(hk.Args()).StringValue()+"-"+path(hk.Args()).StringValue()),
				tracing.ComponentTypeES
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			span.SetAttributes(semconv.DBSystemElasticsearch)
			span.SetAttributes(semconv.DBConnectionString(endpoint(args).StringValue()))
			span.SetAttributes(semconv.DBOperation(method(args).StringValue() + "-" + path(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagUUID, render.PatternUUID(args).StringValue()))
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			span.SetAttributes(semconv.DBStatement(requestBody(args).StringValue()))
			if err := render.PatternError(args).StringValue(); err != "" {
				span.SetStatus(codes.Error, err)
			}
		}).
		RegisterSentryBreadCrumbHook(func(hk *hook.Hook) *sentry.Breadcrumb {
			args := hk.Args()
			return &sentry.Breadcrumb{
				Category: "ELASTICSEARCH",
				Data: render.NewPatternResultMap().
					Add(esExtra(args)).
					Add(render.PatternSource(args)).
					Add(render.PatternStartTime(args)).
					Add(render.PatternEndTime(args)),
			}
		})
}

// 渲染模版
var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	"X": esExtra,
	"a": statusCode,
	"I": endpoint,
	"R": requestBody,
	"r": responseBody,
	"M": method,
	"u": path,
}, render.CommonPatternMap)

// 汇总的es参数
func esExtra(args render.PatternArgs) render.PatternResult {
	return render.AggregatePatternFunc("es", []render.PatternFunc{
		endpoint, statusCode, method, path, requestBody, responseBody,
		render.PatternDuration,
		render.PatternSpanID,
	})(args)
}

// 连接地址
func endpoint(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("endpoint", args.GetOrDefault("endpoint", ""))
}

// 状态码
func statusCode(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("status_code", args.GetOrDefault("status_code", -1))
}

// 请求方法
func method(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("method", args["method"])
}

// 请求路径
func path(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("path", args["path"])
}

// 请求
func requestBody(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("request_body", args["request_body"])
}

// 响应
func responseBody(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("response_body", args["response_body"])
}
