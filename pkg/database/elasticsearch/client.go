package elasticsearch

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/pkg/errors"

	esV6 "github.com/elastic/go-elasticsearch/v6"
	esV7 "github.com/elastic/go-elasticsearch/v7"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

// New 新建es客户端
func New(c *Config) (db *DB) {
	if c == nil {
		panic("es config is nil")
	}

	if c.DSN == nil {
		panic("es must be set dsn")
	}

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
		c.Config.OutFile = _infoFile
	}

	if c.MaxIdleConn == 0 {
		c.MaxIdleConn = DefaultMaxIdleConn
	}

	if c.MaxIdleConnPerHost == 0 {
		c.MaxIdleConnPerHost = DefaultMaxIdleConnPerHost
	}

	if c.IdleConnTimeout == 0 {
		c.IdleConnTimeout = ctime.Duration(DefaultIdleConnTimeout)
	}

	db = &DB{conf: c, manager: NewHookManager(c.Config)}
	if err := db.init(); err != nil {
		panic(err)
	}

	if err := db.Ping(context.Background()); err != nil {
		panic(err)
	}

	return db
}

func (db *DB) init() (err error) {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		DisableKeepAlives:     db.conf.DisableKeepAlive,
		MaxIdleConns:          db.conf.MaxIdleConn,
		MaxIdleConnsPerHost:   db.conf.MaxIdleConnPerHost,
		MaxConnsPerHost:       db.conf.MaxConnPerHost,
		IdleConnTimeout:       time.Duration(db.conf.IdleConnTimeout),
		TLSHandshakeTimeout:   3 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	switch db.conf.Version {
	case VersionV6:
		cfg := esV6.Config{
			Addresses:     db.conf.DSN.Addresses,
			Username:      db.conf.DSN.UserName,
			Password:      db.conf.DSN.Password,
			DisableRetry:  db.conf.DisableRetry,
			EnableMetrics: db.conf.EnableMetrics,
			MaxRetries:    db.conf.MaxRetries,
			Transport:     transport,
		}
		db.v6Client, err = esV6.NewClient(cfg)
	case VersionV7:
		cfg := esV7.Config{
			Addresses:     db.conf.DSN.Addresses,
			Username:      db.conf.DSN.UserName,
			Password:      db.conf.DSN.Password,
			DisableRetry:  db.conf.DisableRetry,
			EnableMetrics: db.conf.EnableMetrics,
			MaxRetries:    db.conf.MaxRetries,
			Transport:     transport,
		}
		db.v7Client, err = esV7.NewClient(cfg)
	default:
		return errors.New("version invalid")
	}

	if err != nil {
		return
	}

	return
}
