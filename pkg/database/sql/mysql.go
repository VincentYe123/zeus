package sql

import (
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"

	"github.com/pkg/errors"
	// database driver
	_ "github.com/go-sql-driver/mysql"
)

// NewMySQL 新建mysql客户端
func NewMySQL(c *Config) (db *OrmDB) {
	if c == nil {
		panic("mysql config is nil")
	}

	c.DBType = DBTypeMysql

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
		panic(errors.Wrap(err, "open mysql error"))
	}
	return
}
