package mongo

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
	_infoFile = "mongoInfo.log"

	defaultPattern = "%J{tseUSX}"
)

// NewHookManager 新建钩子管理器
func NewHookManager(renderConfig *render.Config, dsnStr string) *hook.Manager {
	return hook.NewManager().
		AddArg("dsn", dsnStr).
		RegisterLogHook(renderConfig, patternMap).
		RegisterHook(func(hk *hook.Hook) {
			args := hk.Args()

			metric.MongoRequestTotal.With(
				prometheus.Labels{
					"web_url":         render.PatternWebURL(args).StringValue(),
					"web_method":      render.PatternWebMethod(args).StringValue(),
					"func_name":       funcName(args).StringValue(),
					"db_name":         dbName(args).StringValue(),
					"collection_name": collectionName(args).StringValue(),
				},
			).Inc()
		}, func(hk *hook.Hook) {
			args := hk.Args()

			metric.MongoRequestDurationSummary.With(
				prometheus.Labels{
					"func_name":       funcName(args).StringValue(),
					"db_name":         dbName(args).StringValue(),
					"collection_name": collectionName(args).StringValue(),
				},
			).Observe(render.PatternDuration(args).Float64Value())
		}).
		RegisterTracingHook(func(hk *hook.Hook) (string, tracing.ComponentType) {
			return fmt.Sprintf("%s%s", tracing.SpanPrefixMongo, funcName(hk.Args()).StringValue()),
				tracing.ComponentTypeMongoDB
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			span.SetAttributes(semconv.DBSystemMongoDB)
			span.SetAttributes(semconv.DBConnectionString(dsn(args).StringValue()))
			span.SetAttributes(semconv.DBOperation(funcName(args).StringValue()))
			span.SetAttributes(semconv.DBMongoDBCollection(collectionName(args).StringValue()))
			span.SetAttributes(semconv.DBStatement(command(args).StringValue()))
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
				Category: "MONGO",
				Data: render.NewPatternResultMap().
					Add(mongoExtra(args)).
					Add(render.PatternSource(args)).
					Add(render.PatternStartTime(args)).
					Add(render.PatternEndTime(args)),
			}
		})
}

// 渲染模版
var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	"X": mongoExtra,
	"D": dsn,
	"N": dbName,
	"n": collectionName,
	"F": funcName,
	"C": command,
}, render.CommonPatternMap)

// 汇总的mongo参数
func mongoExtra(args render.PatternArgs) render.PatternResult {
	return render.AggregatePatternFunc("mongo", []render.PatternFunc{
		dsn, dbName, collectionName, funcName, command,
		render.PatternDuration, render.PatternSpanID,
	})(args)
}

// 数据源
func dsn(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("dsn", args["dsn"])
}

// db名称
func dbName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("db_name", args["db_name"])
}

// 集合名称
func collectionName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("collection_name", args["collection_name"])
}

// 调用函数名称
func funcName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("func_name", args["func_name"])
}

// 参数字段
func command(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("command", args["command"])
}
