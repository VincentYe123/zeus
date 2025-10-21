package sql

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
	_InfoFile = "gormInfo.log"

	defaultPattern = "%J{tseUSX}"
)

// 拼接数据源名称
func concatDataSourceName(dsnConfig *DSNConfig) string {
	return fmt.Sprintf("%s@(%s:%d)/%s",
		dsnConfig.UserName,
		dsnConfig.Endpoint.Address, dsnConfig.Endpoint.Port,
		dsnConfig.DBName)
}

// NewHookManager 钩子管理器
func NewHookManager(dbType string, renderConfig *render.Config, dsnConfig *DSNConfig) *hook.Manager {
	return hook.NewManager().
		AddArg("dsn", concatDataSourceName(dsnConfig)).
		AddArg("level", dbType).
		RegisterLogHook(renderConfig, patternMap).
		RegisterHook(func(hk *hook.Hook) {
			args := hk.Args()

			metric.GormRequestTotal.With(
				prometheus.Labels{
					"web_url":    render.PatternWebURL(args).StringValue(),
					"web_method": render.PatternWebMethod(args).StringValue(),
					"dsn":        dsn(args).StringValue(),
					"operation":  operation(args).StringValue(),
				},
			).Inc()
		}, func(hk *hook.Hook) {
			args := hk.Args()

			metric.GormRequestDurationSummary.With(
				prometheus.Labels{
					"dsn":       dsn(args).StringValue(),
					"operation": operation(args).StringValue(),
				},
			).Observe(render.PatternDuration(args).Float64Value())
		}).
		RegisterTracingHook(func(hk *hook.Hook) (string, tracing.ComponentType) {
			return fmt.Sprintf("%s%s", tracing.SpanPrefixGorm, operation(hk.Args()).StringValue()),
				tracing.ComponentTypeSQL
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			span.SetAttributes(semconv.DBSystemMySQL)
			if dbType == DBTypePostgres {
				span.SetAttributes(semconv.DBSystemProgress)
			}

			span.SetAttributes(semconv.DBConnectionString(dsn(args).StringValue()))
			span.SetAttributes(semconv.DBOperation(operation(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagUUID, render.PatternUUID(args).StringValue()))
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			span.SetAttributes(semconv.DBSQLTable(table(args).StringValue()))
			span.SetAttributes(semconv.DBStatement(fullSQL(args).StringValue()))
			if err := render.PatternError(args).StringValue(); err != "" {
				span.SetStatus(codes.Error, err)
			}
		}).
		RegisterSentryBreadCrumbHook(func(hk *hook.Hook) *sentry.Breadcrumb {
			args := hk.Args()
			return &sentry.Breadcrumb{
				Category: "GORM",
				Data: render.NewPatternResultMap().
					Add(gormSQL(args)).
					Add(render.PatternSource(args)).
					Add(render.PatternStartTime(args)).
					Add(render.PatternEndTime(args)),
			}
		})
}

// 渲染模版
var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	"X": gormSQL,
	"D": dsn,
	"R": rows,
	"L": level,
	"F": fullSQL,
	"o": operation,
}, render.CommonPatternMap)

// 汇总的gorm参数
func gormSQL(args render.PatternArgs) render.PatternResult {
	return render.AggregatePatternFunc("gorm", []render.PatternFunc{
		dsn, rows, level, fullSQL, operation,
		render.PatternDuration,
		render.PatternSpanID,
	})(args)
}

// 数据源名称
func dsn(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("dsn", args.GetOrDefault("dsn", ""))
}

// 操作行数
func rows(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("rows", args.GetOrDefault("rows", -1))
}

// gorm日志等级
func level(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("level", args.GetOrDefault("level", ""))
}

// gorm操作符
func operation(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("operation", args.GetOrDefault("operation", ""))
}

// gorm操作表名
func table(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("table", args.GetOrDefault("table", ""))
}

// 完整sql
func fullSQL(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("sql", args.GetOrDefault("sql", ""))
}
