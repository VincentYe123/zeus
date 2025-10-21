package metric

import "github.com/prometheus/client_golang/prometheus"

// HTTPRequestTotal 总请求数量
var HTTPRequestTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "httpclient_request_total",
	},
	[]string{"web_url", "web_method", "host", "method_name"},
)

// HTTPRequestDurationSummary 请求时间柱状图
var HTTPRequestDurationSummary = prometheus.NewSummaryVec(
	prometheus.SummaryOpts{
		Name:       "httpclient_request_duration_millisecond_summary",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.05, 0.95: 0.005, 0.99: 0.005},
	},
	[]string{"host", "method_name"},
)

// HTTPResponseTotal 总响应数量
var HTTPResponseTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "httpclient_response_total",
	},
	[]string{"web_url", "web_method", "host", "method_name", "status_code"},
)

// GoroutineRequestTotal 总请求数量
var GoroutineRequestTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "goroutine_request_total",
	},
	[]string{"web_url", "web_method", "group_name"},
)

// GoroutineRequestDurationSummary 请求时间柱状图
var GoroutineRequestDurationSummary = prometheus.NewSummaryVec(
	prometheus.SummaryOpts{
		Name:       "goroutine_request_duration_millisecond_summary",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.05, 0.95: 0.005, 0.99: 0.005},
	},
	[]string{"group_name", "state"},
)

// GoroutineResponseTotal 总响应数量
var GoroutineResponseTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "goroutine_response_total",
	},
	[]string{"web_url", "web_method", "group_name", "state"},
)
