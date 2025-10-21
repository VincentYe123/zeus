package elasticsearch

import (
	"os"
	"path/filepath"
	"testing"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"

	"github.com/stretchr/testify/assert"
)

var (
	v7DSN         DSNConfig
	v6DSN         DSNConfig
	dbV7          *DB
	dbV6          *DB
	testIndexName string
)

func TestMain(m *testing.M) {
	var unitConfig *test.UnitConfig
	_, _ = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"database.elasticsearch.v7",
	)
	_, unitConfig = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"database.elasticsearch.v6",
	)

	v7DSN = DSNConfig{
		Addresses: unitConfig.Elasticsearch.EsV7.Addresses,
		Password:  unitConfig.Elasticsearch.EsV7.Password,
		UserName:  unitConfig.Elasticsearch.EsV7.UserName,
	}

	v6DSN = DSNConfig{
		Addresses: unitConfig.Elasticsearch.EsV6.Addresses,
		Password:  unitConfig.Elasticsearch.EsV6.Password,
		UserName:  unitConfig.Elasticsearch.EsV6.UserName,
	}

	dbV7 = New(&Config{
		DSN:     &v7DSN,
		Version: "v7",
		Config: &render.Config{
			Stdout: true,
		},
	})

	dbV6 = New(&Config{
		DSN:     &v6DSN,
		Version: "v6",
		Config: &render.Config{
			Stdout: true,
		},
	})

	testIndexName = unitConfig.Elasticsearch.IndexName

	code := m.Run()

	test.CloseUnitProxy()

	os.Exit(code)
}

var testNew = []test.SyncUnitCase{
	{
		Name: "empty config",
		Func: func(t *testing.T) {
			assert.Panics(t, func() {
				New(nil)
			})
		},
	},
	{
		Name: "no version config",
		Func: func(t *testing.T) {
			assert.Panics(t, func() {
				New(&Config{
					DSN: &v7DSN,
				})
			})
		},
	},
	{
		Name: "default config",
		Func: func(t *testing.T) {
			db := New(&Config{
				DSN:     &v7DSN,
				Version: "v7",
			})
			assert.NotNil(t, db)
			assert.NotNil(t, db.conf)

			c := db.conf
			assert.NotNil(t, c.Config)
			assert.Equal(t, defaultPattern, c.StdoutPattern)
			assert.Equal(t, defaultPattern, c.OutPattern)
			assert.Equal(t, _infoFile, c.OutFile)

			assert.Equal(t, DefaultMaxIdleConn, c.MaxIdleConn)
			assert.Equal(t, DefaultMaxIdleConnPerHost, c.MaxIdleConnPerHost)
			assert.Equal(t, ctime.Duration(DefaultIdleConnTimeout), c.IdleConnTimeout)
		},
	},
}

func TestNew(t *testing.T) {
	t.Run("New", func(t *testing.T) {
		test.RunSyncCases(t, testNew...)
	})

	t.Run("DB_Do_v7", func(t *testing.T) {
		test.RunSyncCases(t, testDoWithV7...)
	})

	t.Run("DB_Do_v6", func(t *testing.T) {
		test.RunSyncCases(t, testDoWithV6...)
	})
}
