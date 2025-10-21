package elasticsearch

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	esV6 "github.com/elastic/go-elasticsearch/v6"
	esV7 "github.com/elastic/go-elasticsearch/v7"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/runtime"

	elasticsearchV6 "github.com/elastic/go-elasticsearch/v6/esapi"
	elasticsearchV7 "github.com/elastic/go-elasticsearch/v7/esapi"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

type DB struct {
	// 配置文件
	conf *Config
	// v6客户端
	v6Client *esV6.Client
	// v7客户端
	v7Client *esV7.Client
	// 钩子管理器
	manager *hook.Manager
}

// 操作前注入
func (db *DB) before(req *http.Request) *hook.Hook {
	hk := db.manager.CreateHook(req.Context()).
		AddArg("endpoint", db.GetEndpoint()).
		AddArg("method", req.Method).
		AddArg("path", req.URL.Path).
		AddArg(render.StartTimeArgKey, time.Now()).
		AddArg(render.SourceArgKey, runtime.GetDefaultFilterCallers())

	if req.Body != nil && !db.conf.DisableRequestBody {
		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			goto SkipBody
		}

		err = req.Body.Close()
		if err != nil {
			goto SkipBody
		}

		req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		hk.AddArg("request_body", string(bodyBytes))
	}

SkipBody:
	return hk.ProcessPreHook()
}

// 操作后注入
func (db *DB) after(hk *hook.Hook, err error, reply *http.Response) {
	endTime := time.Now()
	duration := endTime.Sub(hk.Arg(render.StartTimeArgKey).(time.Time))

	hk.AddArg(render.TitleKey, "ELASTICSEARCH").
		AddArg(render.EndTimeArgKey, endTime).
		AddArg(render.DurationArgKey, duration).
		AddArg(render.ErrorArgKey, err).
		AddArg("status_code", reply.StatusCode)

	if reply.Body != nil && !db.conf.DisableResponseBody {
		bodyBytes, err := io.ReadAll(reply.Body)
		if err != nil {
			goto SkipBody
		}

		err = reply.Body.Close()
		if err != nil {
			goto SkipBody
		}

		reply.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		hk.AddArg("response_body", string(bodyBytes))
	}

SkipBody:
	hk.ProcessAfterHook()
}

func (db *DB) GetEndpoint() string {
	return strings.Join(db.conf.DSN.Addresses, ",")
}

func (db *DB) Perform(req *http.Request) (resp *http.Response, err error) {
	hk := db.before(req)

	switch db.conf.Version {
	case VersionV6:
		resp, err = db.v6Client.Perform(req)
	case VersionV7:
		resp, err = db.v7Client.Perform(req)
	}

	db.after(hk, err, resp)
	return
}

func (db *DB) Ping(ctx context.Context) (err error) {
	switch db.conf.Version {
	case VersionV6:
		_, err = elasticsearchV6.PingRequest{}.Do(ctx, db)
	case VersionV7:
		_, err = elasticsearchV7.PingRequest{}.Do(ctx, db)
	}

	return
}
