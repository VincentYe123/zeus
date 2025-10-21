package sql

import (
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"

	"github.com/pkg/errors"
	// database driver
	_ "github.com/jackc/pgx/v5"
)

// NewPostgres 新建postgres客户端
func NewPostgres(c *Config) (db *OrmDB) {
	if c == nil {
		panic("postgres config is nil")
	}

	c.DBType = DBTypePostgres

	if c.Config == nil {
		c.Config = &render.Config{}
	}

	if c.Config.StdoutPattern == "" {
		c.Config.StdoutPattern = defaultPattern
	}

	if c.Config.OutPattern == "" {
		c.Config.OutPattern = defaultPattern
	}

	if c.Config.OutFile == "" {
		c.Config.OutFile = _InfoFile
	}

	db, err := OpenOrm(c)
	if err != nil {
		panic(errors.Wrap(err, "open postgres error"))
	}
	return
}
