package sentry

import (
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook/logger"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/runtime"

	"github.com/getsentry/sentry-go"
)

const (
	_infoFile      = "sentry.log"
	defaultPattern = "%J{tTCX}"
)

var _logger logger.Logger

// 打印日志
func log(event *sentry.Event) {
	_logger.Print(map[string]interface{}{
		render.TitleKey: "SENTRY",
		"tags":          event.Tags,
		"env":           event.Environment,
		"DSN":           _config.DSN,
		"eventID":       event.EventID,
		"source":        runtime.GetDefaultFilterCallers(),
	})
}

// 渲染模版
var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	"C": source,
	"D": DSN,
	"g": tags,
	"i": eventID,
	"m": environment,
	"X": sentryParams,
}, render.CommonPatternMap)

// 日志打印的调用源
func source(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("source", args["source"])
}

// DSN
func DSN(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("DSN", args["DSN"])
}

// Sentry的标签
func tags(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("tags", args["tags"])
}

// 事件ID
func eventID(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("eventID", args["eventID"])
}

// 开发环境
func environment(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("env", args["env"])
}

// Sentry参数汇总
func sentryParams(args render.PatternArgs) render.PatternResult {
	return render.AggregatePatternFunc("sentry", []render.PatternFunc{
		DSN, tags, eventID, environment,
	})(args)
}
