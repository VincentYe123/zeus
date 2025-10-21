package httpclient

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	toxiproxy "github.com/Shopify/toxiproxy/client"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

const (
	// UnitTestK8sConfigDir 单测集群配置目录
	UnitTestK8sConfigDir = "ut-k8s"
)

var (
	c              *Client
	clientEndpoint string
	clientProxy    *toxiproxy.Proxy

	globalTraceConfig tracing.Config
)

func TestMain(m *testing.M) {
	var unitConfig *test.UnitConfig

	clientProxy, unitConfig = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"net.httpclient",
	)
	clientEndpoint = unitConfig.HTTPClient.ClientEndpoint

	test.RunWebServerInBackground(unitConfig.HTTPClient.ServerEndpoint)
	c = NewHTTPClient(&Config{
		RequestTimeout:  ctime.Duration(5 * time.Second),
		RequestBodyOut:  true,
		ResponseBodyOut: true,
		DisableTracing:  true,
		DisableBreaker:  true,
		Config: &render.Config{
			Stdout: true,
			StdoutPattern: "[%s - %e] [%t] [%U] [status: %a] [duration: %d]" +
				" %S  Endpoint: %i  URL: %M::%u , Header: %h , RequestBody: %b , ResponseBody: %B , Extra: %X",
		},
	})

	// 链路追踪单测
	globalTraceConfig = tracing.Config{
		AppName: "z-boot-test",
		Sampler: &tracing.SamplerConfig{
			Param: 1,
		},
		Reporter: &tracing.ReporterConfig{
			CollectorEndpoint: unitConfig.Trace.CollectorEndpoint,
		},
		Config: &render.Config{
			Stdout: true,
		},
		Span: &tracing.SpanConfig{Verbose: true},
	}

	code := m.Run()
	_ = os.RemoveAll(UnitTestK8sConfigDir)

	test.CloseUnitProxy()

	os.Exit(code)
}
