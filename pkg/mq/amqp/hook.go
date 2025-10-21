package amqp

import (
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.19.0"
	oteltrace "go.opentelemetry.io/otel/trace"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

const (
	_infoFile = "queueInfo.log"

	defaultPattern = "%J{tTUX}"
)

// 上下文信息
type spanInfo struct {
	// 消息
	msg []byte
	// 消息类型
	contentType string
	// 额外信息
	extra string
	// 错误
	err error
	// 消费者名称
	consumerName string
}

// NewHookManager 新建钩子管理器
func NewHookManager(id string, renderConfig *render.Config, sessionConfig *SessionConfig) *hook.Manager {
	return hook.NewManager().
		AddArg(render.TitleKey, "AMQP").
		AddArg("session_id", id).
		AddArg("queue_name", sessionConfig.QueueName).
		AddArg("exchange_name", sessionConfig.ExchangeName).
		AddArg("routing_key", sessionConfig.RoutingKey).
		RegisterLogHook(renderConfig, patternMap).
		RegisterTracingHook(func(hk *hook.Hook) (name string, t tracing.ComponentType) {
			return fmt.Sprintf("%s%s", tracing.SpanPrefixAMQP, sessionID(hk.Args()).StringValue()),
				tracing.ComponentTypeAMQP
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()

			span.SetAttributes(semconv.MessagingSystem("rabbitmq"))
			span.SetAttributes(attribute.String(tracing.TagAMQPSessionID, sessionID(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagAMQPExchangeName, exchangeName(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagAMQPQueueName, queueName(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagAMQPRoutingKey, routingKey(args).StringValue()))
			span.SetAttributes(attribute.String(tracing.TagUUID, render.PatternUUID(args).StringValue()))
		}, func(hk *hook.Hook, span oteltrace.Span) {
			args := hk.Args()
			if cn := consumerName(args).StringValue(); cn != "" {
				span.SetAttributes(attribute.String(tracing.TagAMQPConsumerName, cn))
			}
			if extraInfo := extra(args).StringValue(); extraInfo != "" {
				span.SetAttributes(attribute.String(tracing.TagAMQPExtra, extraInfo))
			}
			if err := render.PatternError(args).StringValue(); err != "" {
				span.SetStatus(codes.Error, err)
			}
		})
}

// 渲染模版
var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	"X": amqpExtra,
	"N": queueName,
	"c": exchangeName,
	"r": routingKey,
	"C": contentType,
	"B": body,
	"x": extra,
	"n": consumerName,
	"i": sessionID,
}, render.CommonPatternMap)

// 汇总的queue参数
func amqpExtra(args render.PatternArgs) render.PatternResult {
	return render.AggregatePatternFunc("amqp", []render.PatternFunc{
		queueName, exchangeName,
		routingKey, contentType, body, extra,
		consumerName, sessionID,
		render.PatternSpanID,
	})(args)
}

// 队列名
func queueName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("queue_name", args.GetOrDefault("queue_name", "unknown"))
}

// 交换机名
func exchangeName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("exchange_name", args.GetOrDefault("exchange_name", "unknown"))
}

// 路由key
func routingKey(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("routing_key", args.GetOrDefault("routing_key", "unknown"))
}

// 消息类型
func contentType(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("content_type", args.GetOrDefault("content_type", ""))
}

// 消息体
func body(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("body", args.GetOrDefault("body", ""))
}

// 额外消息
func extra(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("extra", args.GetOrDefault("extra", ""))
}

// 消费者名称
func consumerName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("consumer_name", args.GetOrDefault("consumer_name", ""))
}

// 会话ID
func sessionID(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("session_id", args.GetOrDefault("session_id", ""))
}
