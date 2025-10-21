package sentry

import (
	"context"
	"fmt"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"

	"github.com/getsentry/sentry-go"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
)

var notInitTest = []*testCase{
	{
		Name: "not-init-tags",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			id := CaptureWithTags(context.Background(), errors.New(msg))
			assert.Nil(t, id)

			return func(t *testing.T, transport *TransportMock) {}
		},
	},
	{
		Name: "not-init-breadAndTags",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			id := CaptureWithBreadAndTags(context.Background(), errors.New(msg), nil)
			assert.Nil(t, id)

			return func(t *testing.T, transport *TransportMock) {}
		},
	},
	{
		Name: "not-init-bread",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			bread := &Breadcrumb{
				Category: "not-init",
				Data: map[string]interface{}{
					"some key": msg,
				},
			}
			ctx := AddBreadcrumb(context.Background(), bread)
			hub := GetHubFromContext(ctx)
			assert.Nil(t, hub)

			return func(t *testing.T, transport *TransportMock) {}
		},
	},
	{
		Name: "not-init-message",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			id := CaptureMessage(context.Background(), msg)
			assert.Nil(t, id)

			return func(t *testing.T, transport *TransportMock) {}
		},
	},
}

var tagsTest = []*testCase{
	{
		Name: "tags-normal",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			tag := Tag{
				Key:   "custom-tag",
				Value: msg,
			}
			id := CaptureWithTags(context.Background(), errors.New(msg), tag)
			assert.NotNil(t, id)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByID(transport, id)
				assert.NoError(t, err)
				assertEventDefaultCondition(t, event, errcode.InternalError)
				assertEventTag(t, event, &tag)
				assert.Equal(t, sentry.LevelError, event.Level)
			}
		},
	},
}

var breadAndTagsTest = []*testCase{
	{
		Name: "bread-and-tags-normal",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			tag := Tag{
				Key:   "custom-tag",
				Value: msg,
			}
			bread := &Breadcrumb{
				Category: "normal",
				Data: map[string]interface{}{
					"some key": msg,
				},
			}
			id := CaptureWithBreadAndTags(context.Background(), errors.New(msg), bread, tag)
			assert.NotNil(t, id)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByID(transport, id)
				assert.NoError(t, err)
				assertEventDefaultCondition(t, event, errcode.InternalError)
				assertEventTag(t, event, &tag)
				assertEventBreadcrumb(t, event, bread)
				assert.Equal(t, sentry.LevelError, event.Level)
			}
		},
	},
}

var breadTest = []*testCase{
	{
		Name: "bread-empty-context",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			bread := &Breadcrumb{
				Category: "empty-context",
				Data: map[string]interface{}{
					"some key": msg,
				},
			}
			ctx := AddBreadcrumb(context.Background(), bread)
			hub := GetHubFromContext(ctx)
			assert.NotNil(t, hub)
			id := hub.CaptureException(errors.New(msg))
			assert.NotNil(t, id)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByID(transport, id)
				assert.NoError(t, err)
				assertEventBreadcrumb(t, event, bread)
			}
		},
	},
	{
		Name: "bread-exist-context",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			bread := &Breadcrumb{
				Category: "exist-context",
				Data: map[string]interface{}{
					"some key": msg,
				},
			}
			ctx := AddBreadcrumb(CloneHubOnContext(context.Background()), bread)
			hub := GetHubFromContext(ctx)
			assert.NotNil(t, hub)
			id := hub.CaptureException(errors.New(msg))
			assert.NotNil(t, id)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByID(transport, id)
				assert.NoError(t, err)
				assertEventBreadcrumb(t, event, bread)
			}
		},
	},
}

var messageTest = []*testCase{
	{
		Name: "message-normal",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			id := CaptureMessage(context.Background(), msg)
			assert.NotNil(t, id)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByID(transport, id)
				assert.NoError(t, err)
				assert.Nil(t, event.Extra[ExtraErrorMsg])
				assert.Equal(t, sentry.LevelError, event.Level)
			}
		},
	},
}

var panicTest = []*testCase{
	{
		Name: "panic-normal",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			id := new(sentry.EventID)
			assert.NotPanics(t, func() {
				id = CapturePanic(context.Background(), func() {
					panic(errors.New(msg))
				})
			})
			assert.NotNil(t, id)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByID(transport, id)
				assert.NoError(t, err)
				assertEventDefaultCondition(t, event, errcode.InternalError)
				assert.Equal(t, sentry.LevelFatal, event.Level)
			}
		},
	},
}
