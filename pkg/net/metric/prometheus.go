package metric

import (
	"strconv"
	"time"

	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	// RestfulProtocolLabel restful协议标签
	RestfulProtocolLabel = "Restful"
	KafkaProtocolLabel   = "Kafka"
)

// WebCollector Web收集器
var WebCollector = []prometheus.Collector{
	WebRequestTotal, WebRequestDurationSummary, WebResponseTotal,
}

// DBCollector DB收集器
var DBCollector = []prometheus.Collector{
	MongoRequestTotal, MongoRequestDurationSummary,
	RedisRequestTotal, RedisRequestDurationSummary, RedisPoolDialedTotal, RedisPoolActiveCount, RedisPoolIdleCount,
	GormRequestTotal, GormRequestDurationSummary,
	ESRequestTotal, ESRequestDurationSummary,
	RedlockRequestTotal,
	HbaseRequestTotal, HbaseRequestDurationSummary,
}

// OtherCollector 其他收集器
var OtherCollector = []prometheus.Collector{
	HTTPRequestTotal, HTTPRequestDurationSummary, HTTPResponseTotal,
	GoroutineRequestTotal, GoroutineRequestDurationSummary, GoroutineResponseTotal,
}

// Init 初始化
func Init() {
	collector := make([]prometheus.Collector, 0)
	collector = append(collector, WebCollector...)
	collector = append(collector, DBCollector...)
	collector = append(collector, OtherCollector...)

	CustomInit(collector...)
}

// CustomInit 手动初始化
func CustomInit(cs ...prometheus.Collector) {
	prometheus.MustRegister(cs...)
}

// GinMetricsHandler Gin统计指标处理器
func GinMetricsHandler(ctx *gin.Context) {
	promhttp.Handler().ServeHTTP(ctx.Writer, ctx.Request)
}

// PrometheusMiddleware 普罗米修斯中间件
func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		relativePath := gin.GetGinRelativePath(c)

		start := time.Now()
		WebRequestTotal.With(
			prometheus.Labels{
				"protocol": RestfulProtocolLabel,
				"host":     c.Request.Host,
				"method":   c.Request.Method,
				"url":      relativePath,
			},
		).Inc()

		c.Next()

		errCode := -1
		if value, ok := c.Get(_context.KeyErrCode); ok {
			if code, ok := value.(errcode.Codes); ok {
				errCode = code.Code()
			}
		}
		WebResponseTotal.With(prometheus.Labels{
			"protocol":    RestfulProtocolLabel,
			"host":        c.Request.Host,
			"method":      c.Request.Method,
			"url":         relativePath,
			"status_code": strconv.Itoa(c.Writer.Status()),
			"err_code":    strconv.Itoa(errCode),
		}).Inc()

		duration := time.Since(start)
		WebRequestDurationSummary.With(
			prometheus.Labels{
				"protocol": RestfulProtocolLabel,
				"host":     c.Request.Host,
				"method":   c.Request.Method,
				"url":      relativePath,
			},
		).Observe(float64(duration.Milliseconds()))
	}
}
