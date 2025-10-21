package amqp

import (
	"context"
	"os"
	"strconv"
	"sync/atomic"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

// getUniqueConsumerTag 获取唯一消费者标示
func getUniqueConsumerTag() string {
	tagPrefix := "ctag-"
	tagInfix := os.Args[0]
	tagSuffix := "-" + strconv.FormatUint(atomic.AddUint64(&consumerSeq, 1), 10)

	if len(tagPrefix)+len(tagInfix)+len(tagSuffix) > consumerTagLengthMax {
		tagInfix = "streadway/amqp"
	}

	return tagPrefix + tagInfix + tagSuffix
}

// wrapperContextWithTracerSpan 使用tracer span封装context
func wrapperContextWithTracerSpan(ctx context.Context, spanName string) context.Context {
	tracer := tracing.GetGlobalTracer()
	if tracer == nil || tracer.Tracer == nil {
		return ctx
	}

	ctx, span := tracer.Span(ctx, spanName)
	defer span.End()

	return ctx
}

// buildSimpleSpanInfo 构建简单spanInfo。如果err为空，extra字段为extraPrefix + " success";
// 如果err不为空，extra字段为extraPrefix + " fail"。
func buildSimpleSpanInfo(extraPrefix string, err error) *spanInfo {
	s := &spanInfo{
		extra: extraPrefix,
	}
	return extendSpanInfoWithError(s, err)
}

// extendSpanInfoWithError 使用error扩充span信息
func extendSpanInfoWithError(info *spanInfo, err error) *spanInfo {
	info.err = err
	if info.err == nil {
		info.extra += " success"
	} else {
		info.extra += " fail"
	}
	return info
}
