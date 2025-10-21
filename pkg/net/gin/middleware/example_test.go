package middleware

import (
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/trafficshaping"
)

func ExampleCatchPanicMiddleware() {
	router := gin.New()
	router.Use(CatchPanicMiddleware())
}

func ExampleTimeoutMiddleware() {
	router := gin.New()
	router.Use(TimeoutMiddleware(ctime.Duration(time.Second)))
}

func ExampleTrafficShapingMiddleware() {
	router := gin.New()
	router.Use(TrafficShapingMiddleware([]*trafficshaping.Rule{
		{
			Type:            trafficshaping.QPS,
			ControlBehavior: trafficshaping.Reject,
			Limit:           100,
		},
		{
			Type:            trafficshaping.Concurrency,
			ControlBehavior: trafficshaping.Reject,
			Limit:           100,
		},
	}))
}

func ExampleSetDefaultContextValueMiddleware() {
	router := gin.New()
	router.Use(SetDefaultContextValueMiddleware())
}
