package metric

import "github.com/prometheus/client_golang/prometheus"

// MongoRequestTotal 总请求数量
var MongoRequestTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "mongo_request_total",
	},
	[]string{"web_url", "web_method", "func_name", "db_name", "collection_name"},
)

// MongoRequestDurationSummary 请求时间柱状图
var MongoRequestDurationSummary = prometheus.NewSummaryVec(
	prometheus.SummaryOpts{
		Name:       "mongo_request_duration_millisecond_summary",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.05, 0.95: 0.005, 0.99: 0.005},
	},
	[]string{"func_name", "db_name", "collection_name"},
)

// RedisRequestTotal 总请求数量
var RedisRequestTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "redis_request_total",
	},
	[]string{"web_url", "web_method", "endpoint"},
)

// RedisPoolIdleCount 闲置连接数量
var RedisPoolIdleCount = prometheus.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "redis_pool_idle_count",
	},
	[]string{"endpoint"},
)

// RedisPoolActiveCount 活跃数量
var RedisPoolActiveCount = prometheus.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "redis_pool_active_count",
	},
	[]string{"endpoint"},
)

// RedisPoolDialedTotal 已创建连接数量
var RedisPoolDialedTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "redis_pool_dialed_total",
	},
	[]string{"endpoint"},
)

// RedisRequestDurationSummary 请求时间柱状图
var RedisRequestDurationSummary = prometheus.NewSummaryVec(
	prometheus.SummaryOpts{
		Name:       "redis_request_duration_millisecond_summary",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.05, 0.95: 0.005, 0.99: 0.005},
	},
	[]string{"endpoint"},
)

// GormRequestTotal 总请求数量
var GormRequestTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "gorm_request_total",
	},
	[]string{"web_url", "web_method", "dsn", "operation"},
)

// GormRequestDurationSummary 请求时间柱状图
var GormRequestDurationSummary = prometheus.NewSummaryVec(
	prometheus.SummaryOpts{
		Name:       "gorm_request_duration_millisecond_summary",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.05, 0.95: 0.005, 0.99: 0.005},
	},
	[]string{"dsn", "operation"},
)

// ESRequestTotal 总请求数量
var ESRequestTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "es_request_total",
	},
	[]string{"web_url", "web_method"},
)

// ESRequestDurationSummary 请求时间柱状图
var ESRequestDurationSummary = prometheus.NewSummaryVec(
	prometheus.SummaryOpts{
		Name:       "es_request_duration_millisecond_summary",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.05, 0.95: 0.005, 0.99: 0.005},
	},
	[]string{"endpoint"},
)

// RedlockRequestTotal 总请求数量
var RedlockRequestTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "redlock_request_total",
	},
	[]string{"web_url", "web_method"},
)

// HbaseRequestTotal 总请求数量
var HbaseRequestTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "hbase_request_total",
	},
	[]string{"web_url", "web_method", "endpoint", "operation"},
)

// HbaseRequestDurationSummary 请求时间柱状图
var HbaseRequestDurationSummary = prometheus.NewSummaryVec(
	prometheus.SummaryOpts{
		Name:       "hbase_request_duration_millisecond_summary",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.05, 0.95: 0.005, 0.99: 0.005},
	},
	[]string{"endpoint", "operation", "table"},
)
