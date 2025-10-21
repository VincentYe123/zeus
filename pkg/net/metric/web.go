package metric

import "github.com/prometheus/client_golang/prometheus"

// WebRequestTotal 总请求数量
var WebRequestTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "web_request_total",
	},
	[]string{"protocol", "host", "method", "url"},
)

// WebRequestDurationSummary 请求时间柱状图
var WebRequestDurationSummary = prometheus.NewSummaryVec(
	prometheus.SummaryOpts{
		Name:       "web_request_duration_millisecond_summary",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.05, 0.95: 0.005, 0.99: 0.005},
	},
	[]string{"protocol", "host", "method", "url"},
)

// WebResponseTotal 总响应数量
var WebResponseTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "web_response_total",
	},
	[]string{"protocol", "host", "method", "url", "status_code", "err_code"},
)
