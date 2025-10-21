package sql

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPostgres(t *testing.T) {
	t.Run("NewPostgres", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			assert.NotPanics(t, func() {
				c := NewPostgres(&postgresConfig)
				defer func(c *OrmDB) {
					_ = c.Close()
				}(c)
			})
		})

		t.Run("invalid config", func(t *testing.T) {
			assert.Panics(t, func() {
				NewPostgres(nil)
			})

			assert.Panics(t, func() {
				NewPostgres(&Config{
					DSN: &DSNConfig{
						UserName: "username",
						Password: "password",
						Endpoint: &EndpointConfig{
							Address: "localhost",
							Port:    999999,
						},
					},
					ReadDSN:      postgresConfig.ReadDSN,
					Active:       postgresConfig.Active,
					Idle:         postgresConfig.Idle,
					IdleTimeout:  postgresConfig.IdleTimeout,
					QueryTimeout: postgresConfig.QueryTimeout,
					ExecTimeout:  postgresConfig.ExecTimeout,
					TranTimeout:  postgresConfig.TranTimeout,
				})
			})

			assert.Panics(t, func() {
				NewPostgres(&Config{
					DSN: postgresConfig.DSN,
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
					Active:       postgresConfig.Active,
					Idle:         postgresConfig.Idle,
					IdleTimeout:  postgresConfig.IdleTimeout,
					QueryTimeout: postgresConfig.QueryTimeout,
					ExecTimeout:  postgresConfig.ExecTimeout,
					TranTimeout:  postgresConfig.TranTimeout,
				})
			})
		})

		t.Run("default config", func(t *testing.T) {
			c := NewPostgres(&Config{
				DSN:          postgresConfig.DSN,
				Active:       postgresConfig.Active,
				Idle:         postgresConfig.Idle,
				IdleTimeout:  postgresConfig.IdleTimeout,
				QueryTimeout: postgresConfig.QueryTimeout,
				ExecTimeout:  postgresConfig.ExecTimeout,
				TranTimeout:  postgresConfig.TranTimeout,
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
