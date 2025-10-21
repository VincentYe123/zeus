package tracing

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
)

type jaegerTag struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
	Type  string      `json:"type"`
}

type jaegerSpan struct {
	TraceID       string       `json:"traceID"`
	SpanID        string       `json:"spanID"`
	OperationName string       `json:"operationName"`
	StartTime     int          `json:"startTime"`
	Duration      int          `json:"duration"`
	Tags          []*jaegerTag `json:"tags"`
	ProcessID     string       `json:"processID"`
}

type jaegerTrace struct {
	TraceID   string        `json:"traceID"`
	Spans     []*jaegerSpan `json:"spans"`
	Processes struct {
		P1 struct {
			ServiceName string       `json:"serviceName"`
			Tags        []*jaegerTag `json:"tags"`
		} `json:"p1"`
	} `json:"processes"`
}

type jaegerTraceResp struct {
	Data []*jaegerTrace `json:"data"`
}

func assertJaegerSpanTag(t *testing.T, span *jaegerSpan, tags ...*jaegerTag) {
	if span == nil {
		t.Fatal("span is nil")
		return
	}

	tagsMap := make(map[string]*jaegerTag)
	for _, remoteTag := range span.Tags {
		tagsMap[remoteTag.Key] = remoteTag
	}
	for _, tag := range tags {
		remoteTag, ok := tagsMap[tag.Key]
		assert.True(t, ok)
		assert.Equal(t, tag.Value, remoteTag.Value)
	}
}

func getJaegerTraces(traceID string) ([]*jaegerSpan, error) {
	unitConfig := test.DecodeUnitConfigFromLocal(filepath.Join("..", "..", "..", test.UnitConfigPath))
	request, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		fmt.Sprintf("%s/api/traces/%s", unitConfig.Trace.ApiEndpoint, traceID),
		nil,
	)
	if err != nil {
		return nil, err
	}
	request.Header.Add("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if code := response.StatusCode; code != http.StatusOK {
		return nil, errors.Errorf("status is %d not 200", code)
	}

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	res := new(jaegerTraceResp)
	err = json.Unmarshal(body, &res)
	if err != nil {
		return nil, err
	}

	if len(res.Data) == 0 {
		return nil, errors.New("trace span is empty")
	}

	return res.Data[0].Spans, nil
}
