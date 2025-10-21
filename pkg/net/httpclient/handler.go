package httpclient

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/metric"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/sentry"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.19.0"
	"go.opentelemetry.io/otel/semconv/v1.19.0/httpconv"
	oteltrace "go.opentelemetry.io/otel/trace"

	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"
)

// HandlerFunc 处理方法
type HandlerFunc func(*Span)

// GetOriginHTTPHandler 原始Http处理方法
func GetOriginHTTPHandler() HandlerFunc {
	return func(b *Span) {
		b.startTime = time.Now()
		resp, err := b.originClient.Do(b.Request)
		b.endTime = time.Now()
		b.duration = b.endTime.Sub(b.startTime)
		b.Response = resp
		b.SetError(err)
	}
}

// GetFilterHandler 过滤处理方法
func GetFilterHandler() HandlerFunc {
	return func(b *Span) {
		b.Next()

		filterFunc := b.GetFilterFunc()
		if filterFunc != nil {
			err := filterFunc(b.Request, b.Response)
			b.SetError(err)
		} else {
			GetAccessStatusCodeHandler()(b)
		}
	}
}

// GetAccessStatusCodeHandler 状态码过滤处理方法
func GetAccessStatusCodeHandler() HandlerFunc {
	return func(b *Span) {
		b.Next()

		resp := b.Response
		if resp == nil {
			return
		}

		isAccess := len(b.GetAccessStatusCode()) == 0
		for _, code := range b.GetAccessStatusCode() {
			if resp.StatusCode == code {
				isAccess = true
				break
			}
		}
		if !isAccess {
			b.SetError(errors.New(fmt.Sprintf("status code is %d , can't access", resp.StatusCode)))
		}
	}
}

// GetBreakerHandler 断路器处理方法
func GetBreakerHandler() HandlerFunc {
	return func(b *Span) {
		if b.GetConfig().DisableBreaker {
			b.Next()
			return
		}

		breaker, err := b.GetURLBreaker(b.url)
		if err != nil {
			b.SetError(err)
			return
		}

		err = breaker.Call(b.GetContext(), func() error {
			b.Next()
			return b.GetError()
		}, 0)
		if errcode.EqualError(errcode.BreakerOpenError, err) && b.GetDegradedResponse() != nil {
			b.Response = b.GetDegradedResponse()
			b.SetError(errors.Wrap(errcode.BreakerDegradedError, err.Error()))
		} else if err != nil {
			b.SetError(err)
		}
	}
}

// GetHookHandler 钩子处理方法
func GetHookHandler() HandlerFunc {
	return func(b *Span) {
		hk := b.manager.CreateHook(b.GetContext()).
			AddArg(render.TitleKey, "HTTPCLIENT").
			AddArg(render.SourceArgKey, b.source).
			AddArg("method_name", b.method).
			AddArg("url", b.url).
			AddArg("headers", b.headers.Header).
			AddArg("host", b.host)
		if b.body != nil && b.conf.RequestBodyOut {
			hk.AddArg("request_body", string(b.body))
		}

		hk.ProcessPreHook()
		b.ctx = hk.Context()

		b.Next()

		hk.AddArg(render.StartTimeArgKey, b.startTime).
			AddArg(render.EndTimeArgKey, b.endTime).
			AddArg(render.DurationArgKey, b.duration).
			AddArg("endpoint", b.endpoint).
			AddArg(render.ErrorArgKey, b.GetError())
		if originResponse := b.Response; originResponse != nil {
			hk.AddArg("status_code", originResponse.StatusCode)
			if !b.conf.ResponseBodyOut {
				goto SkipResponse
			}
			bodyBytes, err := io.ReadAll(originResponse.Body)
			if err != nil {
				goto SkipResponse
			}
			err = originResponse.Body.Close()
			if err != nil {
				goto SkipResponse
			}
			originResponse.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			hk.AddArg("response_body", string(bodyBytes))
		}
	SkipResponse:
		hk.ProcessAfterHook()
	}
}

// GetMetricsHandler 统计处理方法
func GetMetricsHandler() HandlerFunc {
	return func(b *Span) {
		b.manager.RegisterHook(func(hk *hook.Hook) {
			args := hk.Args()

			metric.HTTPRequestTotal.With(
				prometheus.Labels{
					"web_url":     render.PatternWebURL(args).StringValue(),
					"web_method":  render.PatternWebMethod(args).StringValue(),
					"host":        host(args).StringValue(),
					"method_name": methodName(args).StringValue(),
				},
			).Inc()
		}, func(hk *hook.Hook) {
			args := hk.Args()

			metric.HTTPRequestDurationSummary.With(
				prometheus.Labels{
					"host":        host(args).StringValue(),
					"method_name": methodName(args).StringValue(),
				},
			).Observe(render.PatternDuration(args).Float64Value())

			metric.HTTPResponseTotal.With(
				prometheus.Labels{
					"web_url":     render.PatternWebURL(args).StringValue(),
					"web_method":  render.PatternWebMethod(args).StringValue(),
					"host":        host(args).StringValue(),
					"method_name": methodName(args).StringValue(),
					"status_code": strconv.Itoa(statusCode(args).IntValue()),
				},
			).Inc()
		})

		b.Next()
	}
}

// GetTracingHandler 链路跟踪处理方法
func GetTracingHandler() HandlerFunc {
	return func(b *Span) {
		if b.GetConfig().DisableTracing {
			b.Next()
			return
		}

		b.manager.RegisterTracingHook(func(hk *hook.Hook) (string, tracing.ComponentType) {
			return fmt.Sprintf("%s%s", tracing.SpanPrefixHTTPClient, host(hk.Args()).StringValue()),
				tracing.ComponentTypeHTTPClient
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			// 向后传递 Header: traceparent
			carrier := propagation.MapCarrier{}
			tracing.GetGlobalTracer().Inject(hk.Context(), carrier)
			for k, v := range carrier {
				b.headers.Set(k, v)
			}

			span.SetAttributes(semconv.HTTPMethod(methodName(args).StringValue()))
			span.SetAttributes(semconv.HTTPURL(urlFuc(args).StringValue()))
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			statusCode := statusCode(args).IntValue()
			span.SetStatus(httpconv.ServerStatus(statusCode))
			if statusCode > 0 {
				span.SetAttributes(semconv.HTTPStatusCode(statusCode))
			}
			if err := render.PatternError(args).StringValue(); err != "" {
				span.SetStatus(codes.Error, err)
			}
		})

		b.Next()
	}
}

// GetSentryHandler sentry处理方法
func GetSentryHandler() HandlerFunc {
	return func(b *Span) {
		if b.GetConfig().DisableSentry {
			b.Next()
			return
		}

		b.manager.RegisterSentryBreadCrumbHook(func(hk *hook.Hook) *sentry.Breadcrumb {
			args := hk.Args()
			return &sentry.Breadcrumb{
				Category: "HTTPCLIENT",
				Data: render.NewPatternResultMap().
					Add(httpClientExtra(args)).
					Add(render.PatternSource(args)).
					Add(render.PatternStartTime(args)).
					Add(render.PatternEndTime(args)),
			}
		})

		b.Next()
	}
}
