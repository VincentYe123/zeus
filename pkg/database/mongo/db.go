package mongo

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/pkg/errors"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.mongodb.org/mongo-driver/mongo/writeconcern"
)

type DB struct {
	// 主连接
	write *Connection
	// 读连接数组
	read []*Connection
	// 读索引号，用于分配读连接
	idx int64
	// 主数据库
	master *DB
	// 配置文件
	conf *Config
}

// Open 打开数据库
func Open(c *Config) (*DB, error) {
	db := new(DB)
	w, err := connect(c, c.DSN)
	if err != nil {
		return nil, err
	}

	if len(c.ReadDSN) == 0 {
		c.ReadDSN = []*DSNConfig{c.DSN}
	}
	rs := make([]*Connection, 0, len(c.ReadDSN))
	for _, rd := range c.ReadDSN {
		r, err := connect(c, rd)
		if err != nil {
			return nil, err
		}
		rs = append(rs, r)
	}
	db.conf = c
	db.write = w
	db.read = rs
	db.master = &DB{write: db.write}

	return db, nil
}

// GetConfig 获取配置文件
func (db *DB) GetConfig() *Config {
	return db.conf
}

// Connection 获取写连接
func (db *DB) Connection() *Connection {
	return db.write
}

// ReadOnlyConnection 获取只读连接
func (db *DB) ReadOnlyConnection() *Connection {
	return db.read[db.readIndex()]
}

// Collection 设置写连接的collection
func (db *DB) Collection(collectionName string) *mongo.Collection {
	return db.Connection().Collection(collectionName)
}

// ReadOnlyCollection 设置只读连接的collection
func (db *DB) ReadOnlyCollection(collectionName string) *mongo.Collection {
	return db.ReadOnlyConnection().Collection(collectionName)
}

// PrimaryCollection 设置主连接的collection
func (db *DB) PrimaryCollection(collectionName string) *mongo.Collection {
	return db.Connection().Collection(collectionName, options.Collection().SetReadPreference(readpref.Primary()))
}

// Close 关闭连接
func (db *DB) Close(c context.Context) (err error) {
	if e := db.write.Disconnect(c); e != nil {
		err = errors.WithStack(e)
	}

	for _, rd := range db.read {
		if e := rd.Disconnect(c); e != nil {
			err = errors.WithStack(e)
		}
	}
	return
}

// Ping Ping操作
func (db *DB) Ping(c context.Context) (err error) {
	if err = db.Connection().ping(c, readpref.Primary()); err != nil {
		return
	}
	for _, rd := range db.read {
		if err = rd.ping(c, readpref.Secondary()); err != nil {
			return
		}
	}
	return
}

func concatConnectURI(dsnConfig *DSNConfig) string {
	endpoints := make([]string, 0)
	for _, endpoint := range dsnConfig.Endpoints {
		endpoints = append(endpoints, fmt.Sprintf("%s:%d", endpoint.Address, endpoint.Port))
	}

	uri := fmt.Sprintf("mongodb://%s:%s@%s/%s",
		dsnConfig.UserName, dsnConfig.Password, strings.Join(endpoints, ","),
		dsnConfig.DBName)
	if len(dsnConfig.Options) != 0 {
		uri = fmt.Sprintf("%s?%s", uri, strings.Join(dsnConfig.Options, "&"))
	}

	return uri
}

// connect 进行数据库连接
func connect(c *Config, dsnConfig *DSNConfig) (*Connection, error) {
	opt := options.Client()
	opt.SetMaxConnIdleTime(time.Duration(c.IdleTimeout))
	opt.SetMaxPoolSize(uint64(c.MaxPoolSize))
	opt.SetMinPoolSize(uint64(c.MinPoolSize))
	readPreference, err := readpref.New(readpref.SecondaryPreferredMode)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	opt.SetReadPreference(readPreference)
	opt.SetWriteConcern(writeconcern.Majority())
	opt.ApplyURI(concatConnectURI(dsnConfig))

	RegisterCustomCallbacks(opt, NewHookManager(c.Config, dsnConfig.UserName))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, opt)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return &Connection{
		Client: client,
		conf:   c,
		dbName: dsnConfig.DBName,
	}, nil
}

// readIndex 获取读连接索引
func (db *DB) readIndex() int {
	if len(db.read) == 0 {
		return 0
	}
	v := atomic.AddInt64(&db.idx, 1) % int64(len(db.read))
	atomic.StoreInt64(&db.idx, v)
	return int(v)
}
