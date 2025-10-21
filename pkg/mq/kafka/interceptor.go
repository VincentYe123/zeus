package kafka

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/IBM/sarama"
	"github.com/gofrs/uuid/v5"
	"github.com/prometheus/client_golang/prometheus"
	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/metric"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
	"go.opentelemetry.io/otel/propagation"
	oteltrace "go.opentelemetry.io/otel/trace"
)

const (
	messageIDHeaderName = "message_id"
	spanHeaderName      = "span_id"
	traceHeaderName     = "trace_id"
	clientTyperProducer = "PRODUCER"
	clientTyperConsume  = "CONSUME"
	clientTyperSystem   = "SYSTEM"
)

type Interceptor struct {
	// 钩子管理器
	manager *hook.Manager
	tracer  *tracing.Tracer

	brokerURL string
}

// NewInterceptor processes span for intercepted messages and add some
// headers with the span data.
func NewInterceptor(config *Config) *Interceptor {
	brokerURL := strings.Join(getAddr(config.Endpoints), ",")
	return &Interceptor{
		manager:   NewHookManager(config.Config, brokerURL, config.AppID),
		tracer:    tracing.GetGlobalTracer(),
		brokerURL: brokerURL,
	}
}

func (oi *Interceptor) OnSend(msg *sarama.ProducerMessage) {
	ctx := context.WithValue(context.Background(), _context.KeyUUID, uuid.Must(uuid.NewV4()).String())
	if oi.tracer != nil && oi.tracer.Tracer != nil && tracing.IsSupport(tracing.ComponentTypeKafka) {
		opts := []oteltrace.SpanStartOption{
			oteltrace.WithSpanKind(oteltrace.SpanKindProducer),
		}

		var span oteltrace.Span
		ctx, span = oi.tracer.Start(ctx, fmt.Sprintf("%s%s", tracing.SpanPrefixKafka, clientTyperProducer), opts...)
		defer span.End()
	}

	hk := oi.manager.CreateHook(ctx)
	hk.AddArg("topic", msg.Topic)
	hk.AddArg("message", msg.Value)
	hk.AddArg("client_type", clientTyperProducer)
	hk.ProcessPreHook()
	span := hk.GetSpan()
	if span != nil {
		// remove existing partial tracing headers if exists
		noTraceHeaders := msg.Headers[:0]
		for _, h := range msg.Headers {
			key := string(h.Key)
			if key != traceHeaderName && key != spanHeaderName && key != messageIDHeaderName {
				noTraceHeaders = append(noTraceHeaders, h)
			}
		}

		traceHeaders := []sarama.RecordHeader{
			{Key: []byte(traceHeaderName), Value: []byte(span.SpanContext().TraceID().String())},
			{Key: []byte(spanHeaderName), Value: []byte(span.SpanContext().SpanID().String())},
			{Key: []byte(messageIDHeaderName), Value: []byte(span.SpanContext().SpanID().String())},
		}

		carrier := propagation.MapCarrier{}
		oi.tracer.Inject(hk.Context(), carrier)
		for k, v := range carrier {
			traceHeaders = append(traceHeaders, sarama.RecordHeader{Key: []byte(k), Value: []byte(v)})
		}

		msg.Headers = append(noTraceHeaders, traceHeaders...)
		hk.SetContext(context.WithValue(hk.Context(), _context.KeyUUID, span.SpanContext().TraceID().String()))
	}

	hk.AddArg("header", msg.Headers)
	hk.ProcessAfterHook()
}

func (oi *Interceptor) OnConsume(msg *sarama.ConsumerMessage) {
	hk := oi.manager.CreateHook(GetKafkaConsumeCtx(msg))
	hk.AddArg("topic", msg.Topic)
	hk.AddArg("header", msg.Headers)
	hk.AddArg("message", string(msg.Value))
	hk.AddArg("client_type", clientTyperConsume)

	hk.ProcessPreHook()
	metric.WebRequestTotal.With(
		prometheus.Labels{
			"protocol": metric.KafkaProtocolLabel,
			"host":     "",
			"method":   clientTyperConsume,
			"url":      msg.Topic,
		},
	).Inc()

	hk.ProcessAfterHook()
}

func GetKafkaConsumeCtx(msg *sarama.ConsumerMessage) context.Context {
	ctx := context.Background()
	carrier := propagation.MapCarrier{}
	id := uuid.Must(uuid.NewV4()).String()
	for _, h := range msg.Headers {
		if string(h.Key) == traceHeaderName {
			id = string(h.Value)
			continue
		}

		if string(h.Key) == tracing.TraceParentHeader {
			carrier[string(h.Key)] = string(h.Value)
			continue
		}

		if string(h.Key) == tracing.TraceStateHeader {
			carrier[string(h.Key)] = string(h.Value)
			continue
		}
	}

	tracer := tracing.GetGlobalTracer()
	if tracer != nil && tracer.Tracer != nil && tracing.IsSupport(tracing.ComponentTypeKafka) {
		ctx = tracer.Extract(ctx, carrier)
		opts := []oteltrace.SpanStartOption{
			oteltrace.WithSpanKind(oteltrace.SpanKindConsumer),
		}

		var span oteltrace.Span
		ctx, span = tracer.Start(ctx, fmt.Sprintf("%s%s", tracing.SpanPrefixKafka, clientTyperConsume), opts...)
		defer span.End()
	}

	ctx = context.WithValue(ctx, _context.KeyUUID, id)
	ctx = context.WithValue(ctx, _context.KeyRequestPath, msg.Topic)
	ctx = context.WithValue(ctx, _context.KeyRequestMethod, clientTyperConsume)
	return ctx
}

func ReportKafkaConsumeMetric(msg *sarama.ConsumerMessage, duration time.Duration, err error) {
	errCode := -1
	if err == nil {
		errCode = 0
	}

	var code errcode.Codes
	if errors.As(err, &code) {
		errCode = code.Code()
	}

	metric.WebResponseTotal.With(prometheus.Labels{
		"protocol":    metric.KafkaProtocolLabel,
		"host":        "",
		"method":      clientTyperConsume,
		"url":         msg.Topic,
		"status_code": "",
		"err_code":    strconv.Itoa(errCode),
	}).Inc()

	metric.WebRequestDurationSummary.With(
		prometheus.Labels{
			"protocol": metric.KafkaProtocolLabel,
			"host":     "",
			"method":   clientTyperConsume,
			"url":      msg.Topic,
		},
	).Observe(float64(duration.Milliseconds()))
}
