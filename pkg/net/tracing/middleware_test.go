package tracing

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	semconv "go.opentelemetry.io/otel/semconv/v1.19.0"

	"github.com/stretchr/testify/assert"
	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
)

var middlewareTest = []*testCase{
	{
		Name: "middleware-normal",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T)) {
			New(&globalConfig)
			defer Close()

			var traceID string
			duration := time.Millisecond
			router := gin.New()
			router.Use(gin.GetDefaultFormatter(&gin.Config{
				Config: &render.Config{
					Stdout: true,
				},
			}))
			router.Use(ExtractFromUpstream())
			router.Use(InjectToDownstream())
			router.GET("/:id", func(c *gin.Context) {
				id, err := GetTraceIDFromContext(c)
				assert.NoError(t, err)
				traceID = id

				time.Sleep(duration)

				c.JSON(http.StatusOK, nil)
			})

			st := time.Now().UnixNano()
			r, err := test.GinJSONRequest(router, "GET", "/123", nil, nil, nil)
			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, r.Code)
			assert.NotEmpty(t, traceID)

			return func(t *testing.T) {
				spans, err := getJaegerTraces(traceID)
				assert.NoError(t, err)
				assert.Equal(t, 1, len(spans))
				span := spans[0]
				assert.True(t, strings.Contains(span.TraceID, traceID))
				assert.Equal(t, fmt.Sprintf("%s/:id", SpanPrefixWeb), span.OperationName)
				assert.GreaterOrEqual(t, span.StartTime*int(time.Microsecond), int(st))
				assert.GreaterOrEqual(t, span.Duration*int(time.Microsecond), int(duration))
				assertJaegerSpanTag(t, span, &jaegerTag{
					Key:   string(semconv.HTTPMethodKey),
					Value: http.MethodGet,
				}, &jaegerTag{
					Key:   string(semconv.HTTPStatusCodeKey),
					Value: float64(http.StatusOK),
				}, &jaegerTag{
					Key:   string(semconv.HTTPURLKey),
					Value: "/123",
				}, &jaegerTag{
					Key:   "uuid",
					Value: "unknown",
				})
			}
		},
	},
	{
		Name: "restful_unsupported-type",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T)) {
			New(&Config{
				AppName:  globalConfig.AppName,
				Sampler:  globalConfig.Sampler,
				Reporter: globalConfig.Reporter,
				Span: &SpanConfig{
					Verbose: false,
					SampleComponentTypes: []ComponentType{
						ComponentTypeTest,
					},
				},
				Config: globalConfig.Config,
			})
			defer Close()

			var traceID string
			duration := time.Millisecond
			router := gin.New()
			router.Use(gin.GetDefaultFormatter(&gin.Config{
				Config: &render.Config{
					Stdout: true,
				},
			}))
			router.Use(ExtractFromUpstream())
			router.Use(InjectToDownstream())
			router.GET("/:id", func(c *gin.Context) {
				id, err := GetTraceIDFromContext(c)
				assert.Error(t, err)
				traceID = id

				time.Sleep(duration)

				c.JSON(http.StatusOK, nil)
			})

			r, err := test.GinJSONRequest(router, "GET", "/123", nil, nil, nil)
			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, r.Code)
			assert.Empty(t, traceID)

			return func(t *testing.T) {}
		},
	},
}
