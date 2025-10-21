package tracing

import (
	"fmt"

	hooklogger "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook/logger"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

const (
	_infoFile = "tracingInfo.log"
	title     = "OPENTRACING"

	ErrorLevel = "ERROR"
	InfoLevel  = "INFO"

	defaultPattern = "%J{tTX}"
)

type Logger struct {
	hooklogger.Logger
}

// Infof 实现jaeger中logger接口
func (logger Logger) Infof(msg string, args ...interface{}) {
	m := make(map[string]interface{})
	m[render.TitleKey] = title
	m["level"] = InfoLevel
	m["message"] = fmt.Sprintf(msg, args...)
	logger.Print(m)
}

// Error 实现jaeger中logger接口
func (logger Logger) Error(msg string) {
	m := make(map[string]interface{})
	m[render.TitleKey] = title
	m["level"] = ErrorLevel
	m["message"] = msg
	logger.Print(m)
}

var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	"X": tracingExtra,
	"L": level,
	"M": message,
}, render.CommonPatternMap)

// 汇总的tracing参数
func tracingExtra(args render.PatternArgs) render.PatternResult {
	return render.AggregatePatternFunc("OpenTelemetry", []render.PatternFunc{level, message})(args)
}

// 日志级别
func level(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("level", args["level"])
}

// 日志消息
func message(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("message", args["message"])
}
