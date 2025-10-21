package tracing

import (
	"fmt"

	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	_gin "gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.19.0"
	"go.opentelemetry.io/otel/semconv/v1.19.0/httpconv"
	oteltrace "go.opentelemetry.io/otel/trace"
)

// ExtractFromUpstream 从上游解析中间件
func ExtractFromUpstream() _gin.HandlerFunc {
	if _tracer.Tracer == nil {
		panic("Tracer is nil")
	}

	return func(c *_gin.Context) {
		if !IsSupport(ComponentTypeRestful) {
			c.Next()
			return
		}

		ctx := _tracer.Extract(c.Request.Context(), propagation.HeaderCarrier(c.Request.Header))
		opts := []oteltrace.SpanStartOption{
			oteltrace.WithAttributes(httpconv.ServerRequest(_tracer.conf.AppName, c.Request)...),
			oteltrace.WithSpanKind(oteltrace.SpanKindServer),
		}
		relativePath := _gin.GetGinRelativePath(c)
		ctx, span := _tracer.Start(ctx, fmt.Sprintf("%s%s", SpanPrefixWeb, relativePath), opts...)
		defer span.End()

		c.Request = c.Request.WithContext(ctx)
		c.Set(_context.KeyTraceID, span.SpanContext().TraceID().String())

		c.Next()

		span.SetAttributes(semconv.HTTPMethod(c.Request.Method))
		span.SetAttributes(semconv.HTTPURL(c.Request.URL.String()))
		span.SetAttributes(attribute.String(TagComponentType, string(ComponentTypeRestful)))
		span.SetAttributes(attribute.String(TagUUID, _context.GetStringOrDefault(c, _context.KeyUUID, "unknown")))
		status := c.Writer.Status()
		span.SetStatus(httpconv.ServerStatus(status))
		if status > 0 {
			span.SetAttributes(semconv.HTTPStatusCode(status))
		}
		if len(c.Errors) > 0 {
			span.SetStatus(codes.Error, c.Errors.String())
		}
	}
}

// InjectToDownstream 注入到下游中间件
func InjectToDownstream() _gin.HandlerFunc {
	if _tracer.Tracer == nil {
		panic("Tracer is nil")
	}

	return func(c *_gin.Context) {
		if !IsSupport(ComponentTypeRestful) {
			c.Next()
			return
		}

		{
			_, err := GetCurrentSpanFromContext(c)
			if err != nil {
				_logger.Error("context haven't span key")
				goto NEXT
			}

			carrier := propagation.MapCarrier{}
			_tracer.Inject(c, carrier)
			for k, v := range carrier {
				c.Header(k, v)
			}
		}

	NEXT:
		c.Next()
	}
}
