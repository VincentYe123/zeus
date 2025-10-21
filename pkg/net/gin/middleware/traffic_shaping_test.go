package middleware

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/trafficshaping"

	"github.com/stretchr/testify/assert"
)

func TestTrafficShapingMiddleware(t *testing.T) {
	t.Run("invalid rule", func(t *testing.T) {
		router := gin.New()
		assert.Panics(t, func() {
			router.Use(TrafficShapingMiddleware([]*trafficshaping.Rule{
				{
					Type:            trafficshaping.QPS,
					ControlBehavior: trafficshaping.Reject,
					MaxWaitingTime:  time.Second,
				},
			}))
		})
	})

	t.Run("reject", func(t *testing.T) {
		router := gin.New()
		router.Use(TrafficShapingMiddleware([]*trafficshaping.Rule{
			{
				Type:            trafficshaping.QPS,
				ControlBehavior: trafficshaping.Reject,
				Limit:           10,
			},
		}))

		router.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, nil)
		})

		wg := new(sync.WaitGroup)
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r, err := test.GinJSONRequest(router, "GET", "/", nil, nil, nil)
				assert.Nil(t, err)
				assert.Equal(t, http.StatusOK, r.Code)
			}()
		}
		wg.Wait()

		r, err := test.GinJSONRequest(router, "GET", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusTooManyRequests, r.Code)
	})
}
