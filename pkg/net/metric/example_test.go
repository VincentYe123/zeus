package metric

import "gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"

func ExampleInit() {
	Init()

	router := gin.New()
	router.Use(PrometheusMiddleware())
	router.GET("/metrics", GinMetricsHandler)
}
