package kafka

import (
	"fmt"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.19.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

const (
	_infoFile      = "kafkaInfo.log"
	defaultPattern = "%J{tTUX}"
)

// NewHookManager 新建钩子管理器
func NewHookManager(renderConfig *render.Config, brokers, appID string) *hook.Manager {
	return hook.NewManager().
		AddArg("title", title).
		AddArg("client_name", appID).
		AddArg("broker_url", brokers).
		RegisterLogHook(renderConfig, patternMap).
		RegisterTracingHook(func(hk *hook.Hook) (name string, t tracing.ComponentType) {
			return fmt.Sprintf("%s%s", tracing.SpanPrefixKafka, topicName(hk.Args()).StringValue()),
				tracing.ComponentTypeKafka
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			span.SetAttributes(semconv.MessagingSystem("kafka"))
			span.SetAttributes(attribute.String(tracing.TagKafkaBrokerURL, brokerURL(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagKafkaTopicName, topicName(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagKafkaClientType, clientType(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagKafkaClientName, clientName(args).StringValue()))
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			span.SetAttributes(attribute.String(tracing.TagUUID, render.PatternUUID(args).StringValue()))
		})
}

// 渲染模版
var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	"X": amqpExtra,
	"b": brokerURL,
	"M": message,
	"H": header,
	"N": topicName,
	"c": clientType,
	"C": clientName,
}, render.CommonPatternMap)

// 汇总的queue参数
func amqpExtra(args render.PatternArgs) render.PatternResult {
	return render.AggregatePatternFunc("kafka", []render.PatternFunc{
		message, header, topicName, clientType, render.PatternSpanID,
	},
	)(args)
}

// 交换机名
func brokerURL(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("broker_url", args.GetOrDefault("broker_url", "unknown"))
}

// 主题名
func topicName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("topic", args.GetOrDefault("topic", "unknown"))
}

// 消息
func header(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("header", args.GetOrDefault("header", ""))
}

// 消息
func message(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("message", args.GetOrDefault("message", ""))
}

// 客户端类型
func clientType(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("client_type", args.GetOrDefault("client_type", "unknown"))
}

// 客户端名称
func clientName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("client_name", args.GetOrDefault("client_name", "unknown"))
}
