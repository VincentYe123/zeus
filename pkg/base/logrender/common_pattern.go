package render

import (
	"fmt"
	"strconv"
	"time"

	oteltrace "go.opentelemetry.io/otel/trace"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
)

// 常用pattern的key
const (
	WebURLArgKey    = "web_url"
	WebMethodArgKey = "web_method"
	UUIDArgKey      = "uuid"
	SourceArgKey    = "source"
	StartTimeArgKey = "start_time"
	EndTimeArgKey   = "end_time"
	DurationArgKey  = "duration"
	ErrorArgKey     = "error"
	TraceSpanKey    = "context_span_current"
	TitleKey        = "title"
)

var CommonPatternMap = map[string]PatternFunc{
	"d": PatternDuration,
	"e": PatternEndTime,
	"p": PatternSpanID,
	"s": PatternStartTime,
	"t": PatternTitle,

	"E": PatternError,
	"S": PatternSource,
	"T": PatternTime,
	"U": PatternUUID,
}

// PatternTitle 日志标题
func PatternTitle(args PatternArgs) PatternResult {
	return NewPatternResult("title", args.GetOrDefault(TitleKey, ""))
}

// PatternSpanID span id
func PatternSpanID(args PatternArgs) PatternResult {
	span, ok := args[TraceSpanKey].(oteltrace.Span)
	if !ok {
		return NewPatternResult("span_id", "")
	}
	return NewPatternResult("span_id", span.SpanContext().SpanID().String())
}

// PatternWebURL web url
func PatternWebURL(args PatternArgs) PatternResult {
	return NewPatternResult("web_url", args.GetOrDefault(WebURLArgKey, ""))
}

// PatternWebMethod web method
func PatternWebMethod(args PatternArgs) PatternResult {
	return NewPatternResult("web_method", args.GetOrDefault(WebMethodArgKey, ""))
}

// PatternDuration 操作持续时间 毫秒级别
func PatternDuration(args PatternArgs) PatternResult {
	originDuration, ok := args[DurationArgKey]
	if !ok {
		return NewPatternResult("duration", float64(-1))
	}

	originValue := float64(originDuration.(time.Duration).Microseconds()) / 1000.0
	duration, err := strconv.ParseFloat(fmt.Sprintf("%.2f", originValue), 64)
	if err != nil {
		duration = originValue
	}

	return NewPatternResult("duration", duration)
}

// PatternTime 当前时间
func PatternTime(args PatternArgs) PatternResult {
	return NewPatternResult("time", time.Now().Format(ctime.FormatLayoutDefaultMillisecond))
}

// PatternEndTime 结束时间
func PatternEndTime(args PatternArgs) PatternResult {
	t, ok := args[EndTimeArgKey].(time.Time)
	if !ok {
		return NewPatternResult("time", "")
	}
	return NewPatternResult("time", t.Format(ctime.FormatLayoutDefaultMillisecond))
}

// PatternStartTime 开始时间
func PatternStartTime(args PatternArgs) PatternResult {
	t, ok := args[StartTimeArgKey].(time.Time)
	if !ok {
		return NewPatternResult("start_time", "")
	}
	return NewPatternResult("start_time", t.Format(ctime.FormatLayoutDefaultMillisecond))
}

// PatternSource 日志打印的调用源
func PatternSource(args PatternArgs) PatternResult {
	return NewPatternResult("source", args.GetOrDefault(SourceArgKey, ""))
}

// PatternUUID context中的uuid
func PatternUUID(args PatternArgs) PatternResult {
	return NewPatternResult("uuid", args.GetOrDefault(UUIDArgKey, "unknown"))
}

// PatternError error
func PatternError(args PatternArgs) PatternResult {
	err := args.GetOrDefault(ErrorArgKey, nil)
	if err == nil {
		return DefaultPatternResult()
	}
	return NewPatternResult("error", fmt.Sprintf("%v", err))
}

// PatternTraceID trace id
func PatternTraceID(args PatternArgs) PatternResult {
	return NewPatternResult("trace_id", "")
}

// MergePatternMaps 将attach合并入dst，返回合并后的dst
func MergePatternMaps(dst, attach map[string]PatternFunc) map[string]PatternFunc {
	for k, v := range attach {
		if _, ok := dst[k]; ok {
			panic("pattern keys conflict: " + k)
		}
		dst[k] = v
	}
	return dst
}
