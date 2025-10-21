package internal

import (
	"context"

	oteltrace "go.opentelemetry.io/otel/trace"

	"github.com/pkg/errors"
)

// WrapperContextWithTracerSpan 使用tracer span封装context
func WrapperContextWithTracerSpan(ctx context.Context, tracer oteltrace.Tracer, spanName string) context.Context {
	ctx, span := tracer.Start(ctx, spanName)
	defer span.End()

	return ctx
}

// GetCurrentSpanFromContext 获取context中的当前Span
func GetCurrentSpanFromContext(ctx context.Context) (oteltrace.Span, error) {
	span := oteltrace.SpanFromContext(ctx)
	if !span.SpanContext().IsValid() {
		return nil, errors.New("context value is null or not span")
	}

	return span, nil
}
