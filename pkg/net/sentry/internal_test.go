package sentry

import (
	"strconv"
	"sync"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/net"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"

	"github.com/getsentry/sentry-go"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
)

type testCase struct {
	Name       string
	Func       func(c *testCase, t *testing.T) (assertFunc func(t *testing.T, transport *TransportMock))
	assertFunc func(t *testing.T, transport *TransportMock)
}

type TransportMock struct {
	mu        sync.Mutex
	events    []*sentry.Event
	lastEvent *sentry.Event
}

func (t *TransportMock) Configure(options sentry.ClientOptions) {}
func (t *TransportMock) SendEvent(event *sentry.Event) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.events = append(t.events, event)
	t.lastEvent = event
}

func (t *TransportMock) Flush(timeout time.Duration) bool {
	return true
}

func (t *TransportMock) Events() []*sentry.Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.events
}

func getSingleSentryEventByException(transport *TransportMock, exceptionMessage string) (*sentry.Event, error) {
	for _, event := range transport.Events() {
		for _, exception := range event.Exception {
			if exception.Value == exceptionMessage {
				return event, nil
			}
		}
	}
	return nil, errors.Errorf("can't not find event: exception_message:%s", exceptionMessage)
}

func getSingleSentryEventByID(transport *TransportMock, id *sentry.EventID) (*sentry.Event, error) {
	for _, event := range transport.Events() {
		if event.EventID == *id {
			return event, nil
		}
	}
	return nil, errors.Errorf("can't not find event: id:%s", *id)
}

func assertEventDefaultCondition(t *testing.T, event *sentry.Event, code errcode.ErrCode) {
	if event == nil {
		t.Fatal("event is nil")
		return
	}

	assert.Equal(t, code.Message(), event.Extra[ExtraErrorMsg])
	assert.Equal(t, globalConfig.Environment, event.Environment)

	ip, err := net.GetInternalIP()
	assert.NoError(t, err)
	assertEventTag(t, event, &Tag{
		Key:   TagInternalIP,
		Value: ip,
	}, &Tag{
		Key:   TagErrorCode,
		Value: strconv.Itoa(code.Code()),
	})

	assert.Equal(t, 1, len(event.Exception))
	assert.Equal(t, code.Error(), event.Exception[0].Type)
}

func assertEventTag(t *testing.T, event *sentry.Event, tags ...*Tag) {
	if event == nil {
		t.Fatal("event is nil")
		return
	}

	for _, tag := range tags {
		v, ok := event.Tags[tag.Key]
		assert.True(t, ok)
		assert.Equal(t, tag.Value, v)
	}
}

func assertEventBreadcrumb(t *testing.T, event *sentry.Event, breads ...*Breadcrumb) {
	if event == nil {
		t.Fatal("event is nil")
		return
	}

	breadMap := make(map[string]*sentry.Breadcrumb)
	for _, bread := range event.Breadcrumbs {
		breadMap[bread.Category] = bread
	}

	for _, bread := range breads {
		remoteBread, ok := breadMap[bread.Category]
		assert.True(t, ok)
		for key, value := range bread.Data {
			v, ok := remoteBread.Data[key]
			assert.True(t, ok)
			assert.Equal(t, value, v)
		}
	}
}
