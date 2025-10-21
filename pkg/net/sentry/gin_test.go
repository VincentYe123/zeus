package sentry

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"

	"github.com/getsentry/sentry-go"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
)

var ginTest = []*testCase{
	{
		Name: "gin-middleware-context",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			engine := gin.New()
			engine.Use(GinMiddleware(nil))
			engine.GET("/:id", func(c *gin.Context) {
				hub := GetHubFromContext(c)
				assert.NotNil(t, hub)
				c.JSON(http.StatusOK, nil)
			})

			r, err := test.GinJSONRequest(engine, "GET", "/123", nil, nil, nil)
			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, r.Code)

			return func(t *testing.T, transport *TransportMock) {}
		},
	},
	{
		Name: "gin-middleware-nil",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())

			isPanic := false
			engine := gin.New()
			engine.Use(func(context *gin.Context) {
				defer func() {
					if r := recover(); r != nil {
						isPanic = true
					}
				}()
				context.Next()
			})
			engine.Use(GinMiddleware(nil))
			engine.GET("/:id", func(c *gin.Context) {
				panic(errors.New(msg))
			})

			r, err := test.GinJSONRequest(engine, "GET", "/123", nil, nil, nil)
			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, r.Code)
			assert.True(t, isPanic)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByException(transport, msg)
				assert.NoError(t, err)
				assertEventDefaultCondition(t, event, errcode.InternalError)
			}
		},
	},
	{
		Name: "gin-middleware-recover",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())

			isPanic := false
			engine := gin.New()
			engine.Use(func(context *gin.Context) {
				defer func() {
					if r := recover(); r != nil {
						isPanic = true
					}
				}()
				context.Next()
			})
			engine.Use(GinMiddleware(&GinOption{
				Recover: true,
			}))
			engine.GET("/:id", func(c *gin.Context) {
				panic(errors.New(msg))
			})

			r, err := test.GinJSONRequest(engine, "GET", "/123", nil, nil, nil)
			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, r.Code)
			assert.False(t, isPanic)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByException(transport, msg)
				assert.NoError(t, err)
				assertEventDefaultCondition(t, event, errcode.InternalError)
			}
		},
	},
	{
		Name: "gin-middleware-global-nil-tag",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())

			var eventID *sentry.EventID
			path := "/:id"
			engine := gin.New()
			engine.Use(func(c *gin.Context) {
				c.Set(_context.KeyRequestPath, path)
				c.Set(_context.KeyRequestMethod, c.Request.Method)
				c.Next()
			})
			engine.Use(GinMiddleware(nil))
			engine.Use(GlobalTagsMiddleware(nil))
			engine.GET("/:id", func(c *gin.Context) {
				eventID = CaptureWithTags(c, errors.New(msg))
				assert.NotNil(t, eventID)
				c.JSON(http.StatusOK, nil)
			})

			r, err := test.GinJSONRequest(engine, "GET", "/123", nil, nil, nil)
			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, r.Code)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByID(transport, eventID)
				assert.NoError(t, err)
				assertEventDefaultCondition(t, event, errcode.InternalError)
				assertEventTag(t, event, &Tag{
					Key:   string(_context.KeyRequestPath),
					Value: "/:id",
				}, &Tag{
					Key:   string(_context.KeyRequestMethod),
					Value: http.MethodGet,
				})
				assert.Equal(t, "unknown", event.Extra[string(_context.KeyUUID)])
				assert.Equal(t, sentry.LevelError, event.Level)
			}
		},
	},
	{
		Name: "gin-middleware-global-normal-tag",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			customTag := Tag{
				Key:   "custom-tag",
				Value: msg,
			}

			var eventID *sentry.EventID
			path := "/:id"
			engine := gin.New()
			engine.Use(func(c *gin.Context) {
				c.Set(_context.KeyRequestPath, path)
				c.Set(_context.KeyRequestMethod, c.Request.Method)
				c.Next()
			})
			engine.Use(GinMiddleware(nil))
			engine.Use(GlobalTagsMiddleware(map[string]string{
				customTag.Key: customTag.Value,
			}))
			engine.GET(path, func(c *gin.Context) {
				eventID = CaptureWithTags(c, errors.New(msg))
				assert.NotNil(t, eventID)
				c.JSON(http.StatusOK, nil)
			})

			r, err := test.GinJSONRequest(engine, "GET", "/123", nil, nil, nil)
			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, r.Code)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByID(transport, eventID)
				assert.NoError(t, err)
				assertEventDefaultCondition(t, event, errcode.InternalError)
				assertEventTag(t, event, &customTag, &Tag{
					Key:   string(_context.KeyRequestPath),
					Value: "/:id",
				}, &Tag{
					Key:   string(_context.KeyRequestMethod),
					Value: http.MethodGet,
				})
				assert.Equal(t, "unknown", event.Extra[string(_context.KeyUUID)])
				assert.Equal(t, sentry.LevelError, event.Level)
			}
		},
	},
}
