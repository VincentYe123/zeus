package mongo

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"

	toxiproxy "github.com/Shopify/toxiproxy/client"
	"github.com/stretchr/testify/assert"
)

var (
	globalConfig      Config
	toxiProxies       []*toxiproxy.Proxy
	toxiReadProxies   []*toxiproxy.Proxy
	globalTraceConfig tracing.Config
)

func TestMain(m *testing.M) {
	var unitConfig *test.UnitConfig
	proxy1, _ := test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"database.mongo.read.1",
	)
	proxy2, _ := test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"database.mongo.read.2",
	)
	toxiReadProxies = []*toxiproxy.Proxy{proxy1, proxy2}

	proxy1, _ = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"database.mongo.1",
	)
	proxy2, unitConfig = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"database.mongo.2",
	)
	toxiProxies = []*toxiproxy.Proxy{proxy1, proxy2}

	endpoints := make([]*EndpointConfig, len(unitConfig.Mongo.Endpoints))
	for i, endpoint := range unitConfig.Mongo.Endpoints {
		endpoints[i] = &EndpointConfig{
			Address: endpoint.Address,
			Port:    endpoint.Port,
		}
	}

	readEndpoints := make([]*EndpointConfig, len(unitConfig.Mongo.ReadEndpoints))
	for i, endpoint := range unitConfig.Mongo.ReadEndpoints {
		readEndpoints[i] = &EndpointConfig{
			Address: endpoint.Address,
			Port:    endpoint.Port,
		}
	}
	globalConfig = Config{
		DSN: &DSNConfig{
			UserName:  unitConfig.Mongo.UserName,
			Password:  unitConfig.Mongo.Password,
			Endpoints: endpoints,
			DBName:    unitConfig.Mongo.DBName,
			Options: []string{
				fmt.Sprintf("replicaSet=%s", unitConfig.Mongo.ReplicaSet),
				"authSource=admin",
			},
		},
		ReadDSN: []*DSNConfig{
			{
				UserName:  unitConfig.Mongo.UserName,
				Password:  unitConfig.Mongo.Password,
				Endpoints: readEndpoints,
				DBName:    unitConfig.Mongo.DBName,
				Options: []string{
					fmt.Sprintf("replicaSet=%s", unitConfig.Mongo.ReplicaSet),
					"authSource=admin",
				},
			},
		},
		ExecTimeout:  ctime.Duration(time.Second * 2),
		QueryTimeout: ctime.Duration(time.Second * 1),
		IdleTimeout:  ctime.Duration(time.Hour * 4),
		MaxPoolSize:  20,
		MinPoolSize:  0,
		Config: &render.Config{
			Stdout: true,
		},
	}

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

	test.CloseUnitProxy()

	os.Exit(code)
}

func TestNewMongo(t *testing.T) {
	t.Run("NewMongo", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			c := NewMongo(&globalConfig)
			err := c.Close(context.Background())
			assert.NoError(t, err)
		})

		t.Run("invalid config", func(t *testing.T) {
			assert.Panics(t, func() {
				NewMongo(nil)
			})

			assert.Panics(t, func() {
				NewMongo(&Config{
					DSN: nil,
				})
			})
		})

		t.Run("default config", func(t *testing.T) {
			c := NewMongo(&Config{
				DSN:          globalConfig.DSN,
				ExecTimeout:  ctime.Duration(time.Second * 2),
				QueryTimeout: ctime.Duration(time.Second * 1),
				IdleTimeout:  ctime.Duration(time.Hour * 4),
				MaxPoolSize:  20,
				MinPoolSize:  10,
			})
			defer c.Close(context.Background())

			conf := c.GetConfig()
			assert.NotNil(t, conf.Config)
			assert.Equal(t, _infoFile, conf.Config.OutFile)
			assert.Equal(t, defaultPattern, conf.Config.StdoutPattern)
			assert.Equal(t, defaultPattern, conf.Config.OutPattern)
			assert.Equal(t, 1, len(conf.ReadDSN))
			assert.Equal(t, conf.DSN, conf.ReadDSN[0])
		})

		t.Run("disconnect", func(t *testing.T) {
			// 断网
			for _, proxy := range toxiProxies {
				err := proxy.Disable()
				assert.NoError(t, err)
			}
			time.Sleep(time.Second)
			defer func() {
				for _, proxy := range toxiProxies {
					err := proxy.Enable()
					assert.NoError(t, err)
				}
				time.Sleep(time.Second)
			}()

			assert.Panics(t, func() {
				_ = NewMongo(&globalConfig)
			})
		})
	})
}
