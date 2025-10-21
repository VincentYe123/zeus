package httpclient

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

func ExampleClient_Builder() {
	cfg := Config{
		RequestTimeout:  ctime.Duration(5 * time.Second),
		RequestBodyOut:  false,
		ResponseBodyOut: false,
		Config: &render.Config{
			Stdout:        false,
			StdoutPattern: "[%T] [%t] [%U] [status: %s] [duration: %D] %S  URL: %M::%u , Header: %h , RequestBody: %b , ResponseBody: %B",
		},
	}
	client := NewHTTPClient(&cfg)

	result := make([]test.JSONResponse, 0)
	err := client.Builder().
		Method(http.MethodGet).
		URL(fmt.Sprintf("http://%s/v1/json", clientEndpoint)).
		Headers(NewJSONHeader()).
		QueryParams(NewURLValue().Add("size", "2")).
		Fetch(context.Background()).
		DecodeJSON(&result)
	if err != nil {
		return
	}
	fmt.Printf("%d\n", len(result))

	// OutPut:
	// 2
}
