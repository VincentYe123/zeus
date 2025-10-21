package sentry

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"

	"github.com/getsentry/sentry-go"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
)

var globalConfig Config

func TestMain(m *testing.M) {
	unitConfig := test.DecodeUnitConfigFromLocal(filepath.Join("..", "..", "..", test.UnitConfigPath))
	globalConfig = Config{
		DSN:         unitConfig.Sentry.DSN,
		Environment: "test",
		Config: &render.Config{
			Stdout: true,
		},
	}

	code := m.Run()

	test.CloseUnitProxy()

	os.Exit(code)
}

var initTest = []*testCase{
	{
		Name: "init-error",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			id := CaptureWithTags(context.Background(), errors.New(msg))
			assert.NotNil(t, id)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByID(transport, id)
				assert.NoError(t, err)
				assertEventDefaultCondition(t, event, errcode.InternalError)
			}
		},
	},
	{
		Name: "init-recover-exception",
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
			}
		},
	},
	{
		Name: "init-recover-message",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			id := new(sentry.EventID)
			assert.NotPanics(t, func() {
				id = CapturePanic(context.Background(), func() {
					panic(msg)
				})
			})
			assert.NotNil(t, id)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByID(transport, id)
				assert.NoError(t, err)
				assert.Equal(t, msg, event.Extra[ExtraErrorMsg])
			}
		},
	},
	{
		Name: "init-nil-exception",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			id := CaptureMessage(context.Background(), msg)
			assert.NotNil(t, id)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByID(transport, id)
				assert.NoError(t, err)
				assert.Nil(t, event.Extra[ExtraErrorMsg])
			}
		},
	},
	{
		Name: "init-errCode-filter",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			id := CaptureWithTags(context.Background(), errcode.InvalidParams)
			assert.NotNil(t, id)

			return func(t *testing.T, transport *TransportMock) {}
		},
	},
	{
		Name: "init-default-tag",
		Func: func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock)) {
			msg := fmt.Sprintf("%s-%d", c.Name, time.Now().UnixNano())
			id := CaptureWithTags(context.Background(), errors.New(msg))
			assert.NotNil(t, id)

			return func(t *testing.T, transport *TransportMock) {
				event, err := getSingleSentryEventByID(transport, id)
				assert.NoError(t, err)
				assertEventDefaultCondition(t, event, errcode.InternalError)
				assertEventTag(t, event, &Tag{
					Key:   "global-default-tag",
					Value: "global",
				})
			}
		},
	},
}

func TestInit(t *testing.T) {
	t.Run("invalid config", func(t *testing.T) {
		assert.Panics(t, func() {
			Init(nil)
		})

		assert.Panics(t, func() {
			Init(&Config{})
		})

		assert.Panics(t, func() {
			Init(&Config{
				DSN: "tcp://localhost:1234",
			})
		})
	})

	t.Run("default config", func(t *testing.T) {
		Init(&Config{
			DSN:         globalConfig.DSN,
			Environment: globalConfig.Environment,
			Config:      nil,
		})
		defer Close()
	})

	t.Run("not init", func(t *testing.T) {
		for _, c := range notInitTest {
			current := c
			t.Run(fmt.Sprintf("%s-run", current.Name), func(t *testing.T) {
				assertFunc := current.Func(current, t)
				current.assertFunc = assertFunc
			})
		}

		for _, c := range notInitTest {
			current := c
			t.Run(fmt.Sprintf("%s-assert", current.Name), func(t *testing.T) {
				current.assertFunc(t, nil)
			})
		}
	})

	t.Run("normal", func(t *testing.T) {
		cases := make([]*testCase, 0)
		cases = append(cases, initTest...)
		cases = append(cases, tagsTest...)
		cases = append(cases, breadAndTagsTest...)
		cases = append(cases, breadTest...)
		cases = append(cases, messageTest...)
		cases = append(cases, panicTest...)
		cases = append(cases, ginTest...)

		Init(&Config{
			DSN:           globalConfig.DSN,
			Environment:   globalConfig.Environment,
			ErrCodeFilter: []string{"1060003"},
			Tags: map[string]string{
				"global-default-tag": "global",
			},
			Config: globalConfig.Config,
		})
		defer Close()
		transport := new(TransportMock)
		sentry.CurrentHub().Client().Transport = transport

		for _, c := range cases {
			current := c
			t.Run(fmt.Sprintf("%s-run", current.Name), func(t *testing.T) {
				assertFunc := current.Func(current, t)
				current.assertFunc = assertFunc
			})
		}

		for _, c := range cases {
			current := c
			t.Run(fmt.Sprintf("%s-assert", current.Name), func(t *testing.T) {
				current.assertFunc(t, transport)
			})
		}
	})
}
