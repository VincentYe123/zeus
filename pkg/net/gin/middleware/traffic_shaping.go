package middleware

import (
	"net/http"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/trafficshaping"
)

// TrafficShapingMiddleware 流量控制中间件
// 当规则错误时，会panic
func TrafficShapingMiddleware(rules []*trafficshaping.Rule) gin.HandlerFunc {
	p, err := trafficshaping.NewPipeline(rules)
	if err != nil {
		panic(err)
	}
	return func(c *gin.Context) {
		err := p.Do(func() {
			c.Next()
		})
		if err != nil {
			c.Writer.WriteHeader(http.StatusTooManyRequests)
			c.Abort()
		}
	}
}
