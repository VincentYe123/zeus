package tracing

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	_gin "gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.19.0"
	oteltrace "go.opentelemetry.io/otel/trace"

	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook/logger"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

type ComponentType string

const (
	TagComponentType = "component.type"
	TagUUID          = "uuid"

	TagGoGroup     = "go.group"
	TagGoGoroutine = "go.goroutine"
	TagGoMode      = "go.mode"

	TagAMQPSessionID    = "amqp.session_id"
	TagAMQPExchangeName = "amqp.exchange_name"
	TagAMQPQueueName    = "amqp.queue_name"
	TagAMQPRoutingKey   = "amqp.routing_key"
	TagAMQPConsumerName = "amqp.consumer_name"
	TagAMQPExtra        = "amqp.extra"

	TagKafkaBrokerURL  = "kafka.broker_url"
	TagKafkaTopicName  = "kafka.topic_name"
	TagKafkaClientType = "kafka.client_type"
	TagKafkaClientName = "kafka.client_name"

	supportedVersion  = 0
	TraceParentHeader = "traceparent"
	TraceStateHeader  = "tracestate"
	TraceName         = "gitlab.qomolo.com/changqing.ye/zeus"
)

var (
	ComponentTypeTest ComponentType = "test"

	ComponentTypeRestful ComponentType = "restful"
	ComponentTypeRedlock ComponentType = "redlock"

	ComponentTypeSQL     ComponentType = "sql"
	ComponentTypeMongoDB ComponentType = "mongoDB"
	ComponentTypeRedis   ComponentType = "redis"
	ComponentTypeES      ComponentType = "elasticsearch"
	ComponentTypeHbase   ComponentType = "hbase"

	ComponentTypeGoroutine ComponentType = "goroutine"

	ComponentTypeHTTPClient ComponentType = "httpclient"

	ComponentTypeAMQP  ComponentType = "amqp"
	ComponentTypeKafka ComponentType = "kafka"
)

var (
	// DefaultSampleComponentTypes 默认采样组件类型
	DefaultSampleComponentTypes = []ComponentType{
		ComponentTypeRestful,
		ComponentTypeHTTPClient,
	}
	// VerboseSampleComponentTypes 详细采样组件类型
	VerboseSampleComponentTypes = []ComponentType{
		ComponentTypeRestful,
		ComponentTypeHTTPClient,
		ComponentTypeRedlock,
		ComponentTypeSQL, ComponentTypeMongoDB, ComponentTypeRedis, ComponentTypeES, ComponentTypeHbase,
		ComponentTypeGoroutine,
		ComponentTypeAMQP, ComponentTypeKafka,
	}
	// TestSampleComponentTypes 测试采样组件类型
	TestSampleComponentTypes = []ComponentType{
		ComponentTypeTest,
		ComponentTypeRestful,
		ComponentTypeHTTPClient,
		ComponentTypeRedlock,
		ComponentTypeSQL, ComponentTypeMongoDB, ComponentTypeRedis, ComponentTypeES, ComponentTypeHbase,
		ComponentTypeGoroutine,
		ComponentTypeAMQP, ComponentTypeKafka,
	}
)

const (
	SpanPrefixWeb        = "[WEB] "
	SpanPrefixHTTPClient = "[HTTPCLIENT] "
	SpanPrefixGorm       = "[GORM] "
	SpanPrefixRedis      = "[REDIS] "
	SpanPrefixMongo      = "[MONGO] "
	SpanPrefixRedlock    = "[REDLOCK] "
	SpanPrefixGoroutine  = "[GOROUTINE] "
	SpanPrefixAMQP       = "[AMQP] "
	SpanPrefixKafka      = "[KAFKA] "
	SpanPrefixES         = "[ELASTICSEARCH] "
	SpanPrefixHbase      = "[HBASE] "
)

var (
	// 全局跟踪器
	_tracer Tracer
	// 全局logger
	_logger Logger
)

type Tracer struct {
	*sdktrace.TracerProvider
	// 跟踪器
	oteltrace.Tracer
	// 日志logger
	logger Logger
	// 配置文件
	conf *Config

	propagation.TextMapPropagator
}

// New 新建跟踪器
func New(c *Config) {
	if c == nil || c.Reporter == nil {
		panic("tracing config is nil")
	}
	if c.Config == nil {
		c.Config = &render.Config{}
	}
	if c.Config.StdoutPattern == "" {
		c.Config.StdoutPattern = defaultPattern
	}
	if c.Config.OutPattern == "" {
		c.Config.OutPattern = defaultPattern
	}
	if c.Config.OutFile == "" {
		c.Config.OutFile = _infoFile
	}
	if c.Sampler == nil || c.Sampler.Param == 0 {
		c.Sampler = &SamplerConfig{Param: 0.01}
	}
	if c.Span == nil {
		c.Span = &SpanConfig{}
	}
	if len(c.Span.SampleComponentTypes) == 0 {
		if c.Span.Verbose {
			c.Span.SampleComponentTypes = VerboseSampleComponentTypes
		} else {
			c.Span.SampleComponentTypes = DefaultSampleComponentTypes
		}
	}

	ctx := context.Background()
	res, err := resource.New(ctx, resource.WithAttributes(semconv.ServiceName(c.AppName)))
	if err != nil {
		panic("failed to create resource: " + err.Error())
	}

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	exporter, err := traceExporter(ctx, c.Reporter.CollectorEndpoint)
	if err != nil {
		panic("failed to create trace exporter: " + err.Error())
	}

	sampler := &filterSampler{
		Sampler:   sdktrace.TraceIDRatioBased(c.Sampler.Param),
		WhiteList: c.Sampler.WhiteList,
		BlackList: append(c.Sampler.BlackList, "/health"),
	}

	bsp := sdktrace.NewBatchSpanProcessor(exporter)
	tracerProvider := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sampler),
		sdktrace.WithResource(res),
		sdktrace.WithSpanProcessor(bsp),
	)

	_logger = Logger{Logger: logger.GetDefaultLogger(c.Config, patternMap)}
	_tracer = Tracer{
		TextMapPropagator: propagation.TraceContext{},
		TracerProvider:    tracerProvider,
		Tracer:            tracerProvider.Tracer(TraceName, oteltrace.WithSchemaURL(semconv.SchemaURL)),
		logger:            _logger,
		conf:              c,
	}
}

type filterSampler struct {
	sdktrace.Sampler
	WhiteList []string
	BlackList []string
}

func (s filterSampler) ShouldSample(p sdktrace.SamplingParameters) sdktrace.SamplingResult {
	psc := oteltrace.SpanContextFromContext(p.ParentContext)
	if strings.HasPrefix(p.Name, SpanPrefixWeb) {
		for _, v := range s.BlackList {
			if p.Name == fmt.Sprintf("%s%s", SpanPrefixWeb, v) {
				return sdktrace.SamplingResult{
					Decision:   sdktrace.Drop,
					Tracestate: psc.TraceState(),
				}
			}
		}

		for _, v := range s.WhiteList {
			if !(p.Name == fmt.Sprintf("%s%s", SpanPrefixWeb, v)) {
				return sdktrace.SamplingResult{
					Decision:   sdktrace.Drop,
					Tracestate: psc.TraceState(),
				}
			}
		}
	}

	if psc.IsValid() && !psc.IsSampled() {
		return sdktrace.SamplingResult{
			Decision:   sdktrace.Drop,
			Tracestate: psc.TraceState(),
		}
	}

	return s.Sampler.ShouldSample(p)
}

func (tc Tracer) Span(ctx context.Context, spanName string, opts ...oteltrace.SpanStartOption) (sc context.Context, span oteltrace.Span) {
	if c, ok := ctx.(*_gin.Context); ok {
		sc, span = tc.Start(c.Request.Context(), spanName, opts...)
	} else {
		sc, span = tc.Start(ctx, spanName, opts...)
	}

	return sc, span
}

func (tc Tracer) Inject(ctx context.Context, carrier propagation.TextMapCarrier) {
	s, err := GetCurrentSpanFromContext(ctx)
	if err != nil {
		return
	}

	sc := s.SpanContext()
	if !sc.IsValid() {
		return
	}

	if ts := sc.TraceState().String(); ts != "" {
		carrier.Set(TraceStateHeader, ts)
	}

	// Clear all flags other than the trace-context supported sampling bit.
	flags := sc.TraceFlags() & oteltrace.FlagsSampled

	h := fmt.Sprintf("%.2x-%s-%s-%s",
		supportedVersion,
		sc.TraceID(),
		sc.SpanID(),
		flags)
	carrier.Set(TraceParentHeader, h)
}

// Close 关闭跟踪器
func Close() {
	if _tracer.Tracer == nil {
		panic("closer is nil")
	}

	err := _tracer.Shutdown(context.Background())
	if err != nil {
		panic(err)
	}

	_tracer = Tracer{
		TextMapPropagator: nil,
		TracerProvider:    nil,
		Tracer:            nil,
		conf:              nil,
	}
}

// IsSupport 是否支持指定类型
func IsSupport(t ComponentType) bool {
	if _tracer.conf == nil {
		return false
	}
	for _, supported := range _tracer.conf.Span.SampleComponentTypes {
		if t == supported {
			return true
		}
	}
	return false
}

// GetGlobalTracer 获取全局追踪器
func GetGlobalTracer() *Tracer {
	return &_tracer
}

// GetTraceIDFromContext 获取context中的trace id
func GetTraceIDFromContext(ctx context.Context) (string, error) {
	id, ok := ctx.Value(_context.KeyTraceID).(string)
	if !ok {
		return "", errors.New("context value is null or not string")
	}

	return id, nil
}

// GetCurrentSpanFromContext 获取context中的当前Span
func GetCurrentSpanFromContext(ctx context.Context) (oteltrace.Span, error) {
	var span oteltrace.Span
	if c, ok := ctx.(*_gin.Context); ok {
		span = oteltrace.SpanFromContext(c.Request.Context())
	} else {
		span = oteltrace.SpanFromContext(ctx)
	}

	if !span.SpanContext().IsValid() {
		return nil, errors.New("context value is null or not span")
	}

	return span, nil
}

func traceExporter(ctx context.Context, endpoint string) (*otlptrace.Exporter, error) {
	ur, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}

	var exporter *otlptrace.Exporter

	switch strings.ToLower(ur.Scheme) {
	case "http", "https":
		exporter, err = httpExporter(ctx, ur.Host)
		if err != nil {
			return nil, err
		}

	case "grpc":
		fallthrough
	default:
		exporter, err = grpcExporter(ctx, ur.Host)
		if err != nil {
			return nil, err
		}
	}

	return exporter, nil
}

func grpcExporter(ctx context.Context, endpoint string) (*otlptrace.Exporter, error) {
	conn, err := grpc.DialContext(ctx, endpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC connection to collector: %w", err)
	}

	traceExporter, err := otlptracegrpc.New(
		ctx,
		otlptracegrpc.WithGRPCConn(conn),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create trace exporter: %w", err)
	}
	return traceExporter, nil
}

func httpExporter(ctx context.Context, endpoint string) (*otlptrace.Exporter, error) {
	opts := []otlptracehttp.Option{
		otlptracehttp.WithEndpoint(endpoint),
		otlptracehttp.WithInsecure(),
	}

	trace, err := otlptracehttp.New(ctx, opts...)

	return trace, err
}
