package sql

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	toxiproxy "github.com/Shopify/toxiproxy/client"
	"github.com/stretchr/testify/assert"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

var (
	mysqlConfig, postgresConfig          Config
	toxiProxy, toxiProxyPostgres         *toxiproxy.Proxy
	toxiReadProxy, toxiReadProxyPostgres *toxiproxy.Proxy

	globalTraceConfig tracing.Config
)

func TestMain(m *testing.M) {
	var unitConfig *test.UnitConfig
	toxiReadProxy, _ = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"database.sql.read",
	)
	toxiProxy, unitConfig = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"database.sql",
	)

	mysqlConfig = Config{
		DSN: &DSNConfig{
			UserName: unitConfig.Mysql.UserName,
			Password: unitConfig.Mysql.Password,
			Endpoint: &EndpointConfig{
				Address: unitConfig.Mysql.Address,
				Port:    unitConfig.Mysql.Port,
			},
			DBName: unitConfig.Mysql.DBName,
			Options: []string{
				"charset=utf8mb4",
				"loc=Local",
				"parseTime=true",
			},
		},
		ReadDSN: []*DSNConfig{
			{
				UserName: unitConfig.Mysql.UserName,
				Password: unitConfig.Mysql.Password,
				Endpoint: &EndpointConfig{
					Address: unitConfig.Mysql.ReadAddress,
					Port:    unitConfig.Mysql.ReadPort,
				},
				DBName: unitConfig.Mysql.DBName,
				Options: []string{
					"charset=utf8mb4",
					"loc=Local",
					"parseTime=true",
				},
			},
		},
		Active:       20,
		Idle:         10,
		IdleTimeout:  ctime.Duration(time.Hour * 4),
		QueryTimeout: ctime.Duration(time.Second * 1),
		ExecTimeout:  ctime.Duration(time.Second * 2),
		TranTimeout:  ctime.Duration(time.Second * 3),
		Config: &render.Config{
			Stdout: true,
		},
	}

	toxiReadProxyPostgres, _ = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"database.postgres.read",
	)
	toxiProxyPostgres, unitConfig = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"database.postgres",
	)

	postgresConfig = Config{
		DSN: &DSNConfig{
			UserName: unitConfig.Postgres.UserName,
			Password: unitConfig.Postgres.Password,
			Endpoint: &EndpointConfig{
				Address: unitConfig.Postgres.Address,
				Port:    unitConfig.Postgres.Port,
			},
			DBName: unitConfig.Postgres.DBName,
			Options: []string{
				"sslmode=disable",
				"TimeZone=Asia/Shanghai",
			},
		},
		ReadDSN: []*DSNConfig{
			{
				UserName: unitConfig.Postgres.UserName,
				Password: unitConfig.Postgres.Password,
				Endpoint: &EndpointConfig{
					Address: unitConfig.Postgres.ReadAddress,
					Port:    unitConfig.Postgres.ReadPort,
				},
				DBName: unitConfig.Mysql.DBName,
				Options: []string{
					"sslmode=disable",
					"TimeZone=Asia/Shanghai",
				},
			},
		},
		Active:       20,
		Idle:         10,
		IdleTimeout:  ctime.Duration(time.Hour * 4),
		QueryTimeout: ctime.Duration(time.Second * 1),
		ExecTimeout:  ctime.Duration(time.Second * 2),
		TranTimeout:  ctime.Duration(time.Second * 3),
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

func TestNewMySQL(t *testing.T) {
	t.Run("NewMySQL", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			assert.NotPanics(t, func() {
				c := NewMySQL(&mysqlConfig)
				defer func(c *OrmDB) {
					_ = c.Close()
				}(c)
			})
		})

		t.Run("invalid config", func(t *testing.T) {
			assert.Panics(t, func() {
				NewMySQL(nil)
			})

			assert.Panics(t, func() {
				NewMySQL(&Config{
					DSN: &DSNConfig{
						UserName: "username",
						Password: "password",
						Endpoint: &EndpointConfig{
							Address: "localhost",
							Port:    999999,
						},
					},
					ReadDSN:      mysqlConfig.ReadDSN,
					Active:       mysqlConfig.Active,
					Idle:         mysqlConfig.Idle,
					IdleTimeout:  mysqlConfig.IdleTimeout,
					QueryTimeout: mysqlConfig.QueryTimeout,
					ExecTimeout:  mysqlConfig.ExecTimeout,
					TranTimeout:  mysqlConfig.TranTimeout,
				})
			})

			assert.Panics(t, func() {
				NewMySQL(&Config{
					DSN: mysqlConfig.DSN,
					ReadDSN: []*DSNConfig{
						{
							UserName: "username",
							Password: "password",
							Endpoint: &EndpointConfig{
								Address: "localhost",
								Port:    999999,
							},
						},
					},
					Active:       mysqlConfig.Active,
					Idle:         mysqlConfig.Idle,
					IdleTimeout:  mysqlConfig.IdleTimeout,
					QueryTimeout: mysqlConfig.QueryTimeout,
					ExecTimeout:  mysqlConfig.ExecTimeout,
					TranTimeout:  mysqlConfig.TranTimeout,
				})
			})
		})

		t.Run("default config", func(t *testing.T) {
			c := NewMySQL(&Config{
				DSN:          mysqlConfig.DSN,
				Active:       mysqlConfig.Active,
				Idle:         mysqlConfig.Idle,
				IdleTimeout:  mysqlConfig.IdleTimeout,
				QueryTimeout: mysqlConfig.QueryTimeout,
				ExecTimeout:  mysqlConfig.ExecTimeout,
				TranTimeout:  mysqlConfig.TranTimeout,
			})
			defer func(c *OrmDB) {
				_ = c.Close()
			}(c)

			conf := c.GetConfig()
			assert.NotNil(t, conf.Config)
			assert.Equal(t, _InfoFile, conf.Config.OutFile)
			assert.Equal(t, defaultPattern, conf.Config.StdoutPattern)
			assert.Equal(t, defaultPattern, conf.Config.OutPattern)
			assert.Equal(t, 1, len(conf.ReadDSN))
			assert.Equal(t, conf.DSN, conf.ReadDSN[0])
		})
	})
}
