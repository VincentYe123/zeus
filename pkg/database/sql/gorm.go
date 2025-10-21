package sql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/pkg/errors"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// OrmDB DB
type OrmDB struct {
	// 主连接
	*gorm.DB
	// 只读连接
	read []*gorm.DB
	// 只读连接索引号
	idx int64
	// 配置文件
	conf *Config
}

// OrmTransactionFunction 事务函数
type OrmTransactionFunction func(ctx context.Context, tx *OrmDB) error

// OpenOrm 打开db
func OpenOrm(c *Config) (*OrmDB, error) {
	ormDB := new(OrmDB)
	ormDB.conf = c

	d, err := connectGORM(c, c.DSN)
	if err != nil {
		return nil, err
	}
	ormDB.DB = d
	if len(c.ReadDSN) == 0 {
		c.ReadDSN = []*DSNConfig{c.DSN}
	}
	rs := make([]*gorm.DB, 0, len(c.ReadDSN))
	for _, rd := range c.ReadDSN {
		d, err := connectGORM(c, rd)
		if err != nil {
			return nil, err
		}
		rs = append(rs, d)
	}
	ormDB.read = rs
	return ormDB, nil
}

// GetConfig 获取配置文件
func (db *OrmDB) GetConfig() *Config {
	return db.conf
}

// Clone 克隆DB
func (db *OrmDB) Clone(write *gorm.DB, read []*gorm.DB) *OrmDB {
	return &OrmDB{
		DB:   write,
		read: read,
		idx:  0,
		conf: db.conf,
	}
}

// Ping 数据库探活
func (db *OrmDB) Ping(c context.Context) (err error) {
	if err = db.ping(c, db.DB); err != nil {
		return
	}
	for _, rd := range db.read {
		if err = db.ping(c, rd); err != nil {
			return
		}
	}
	return
}

// Close 关闭数据库连接
func (db *OrmDB) Close() (err error) {
	if e := closeDBConnection(db.DB); e != nil {
		err = errors.WithStack(e)
	}

	for _, rd := range db.read {
		if e := closeDBConnection(rd); e != nil {
			err = errors.WithStack(e)
		}
	}
	return
}

func closeDBConnection(db *gorm.DB) error {
	rawDB, err := db.DB()
	if err != nil {
		return err
	}

	err = rawDB.Close()
	if err != nil {
		return err
	}
	return nil
}

// Context 设定context
func (db *OrmDB) Context(ctx context.Context) *gorm.DB {
	return db.WithContext(ctx)
}

// DataSource 设定数据源
func (db *OrmDB) DataSource(ctx context.Context, isReadOnly bool) *gorm.DB {
	return db.getCurrentDB(isReadOnly).WithContext(ctx)
}

// Model 设定模型
func (db *OrmDB) Model(ctx context.Context, value interface{}) *gorm.DB {
	return db.DataSource(ctx, false).Model(value)
}

// Table 设定表名
func (db *OrmDB) Table(ctx context.Context, name string, args ...interface{}) *gorm.DB {
	return db.DataSource(ctx, false).Table(name, args...)
}

// ReadOnlyTable 设定只读表名
func (db *OrmDB) ReadOnlyTable(ctx context.Context, name string, args ...interface{}) *gorm.DB {
	return db.DataSource(ctx, true).Table(name, args...)
}

// ReadOnlyModel 设定只读模型
func (db *OrmDB) ReadOnlyModel(ctx context.Context, value interface{}) *gorm.DB {
	return db.DataSource(ctx, true).Model(value)
}

// ReadOnly 获取只读连接
func (db *OrmDB) ReadOnly() *gorm.DB {
	idx := db.readIndex()
	for i := range db.read {
		if rd := db.read[(idx+i)%len(db.read)]; rd != nil {
			return rd
		}
	}
	return db.DB
}

// Raw 使用原生sql查询
func (db *OrmDB) Raw(ctx context.Context, rawSQL string, values ...interface{}) *gorm.DB {
	return db.Context(ctx).Raw(rawSQL, values...)
}

// Exec 执行原生sql
func (db *OrmDB) Exec(ctx context.Context, rawSQL string, values ...interface{}) *gorm.DB {
	return db.Context(ctx).Exec(rawSQL, values...)
}

// Transaction 开启事务
func (db *OrmDB) Transaction(ctx context.Context, transactionFunc OrmTransactionFunction) (err error) {
	transactionCtx, cancel := context.WithTimeout(ctx, time.Duration(db.conf.TranTimeout))
	defer cancel()

	tx := db.WithContext(transactionCtx).Begin(&sql.TxOptions{})
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit().Error
		}
	}()

	txDB := db.Clone(tx, []*gorm.DB{tx})

	err = transactionFunc(transactionCtx, txDB)

	return err
}

func concatConnectURI(dbType string, dsnConfig *DSNConfig) string {
	var uri string
	switch dbType {
	case DBTypeMysql:
		uri = fmt.Sprintf("%s:%s@(%s:%d)/%s",
			dsnConfig.UserName, dsnConfig.Password,
			dsnConfig.Endpoint.Address, dsnConfig.Endpoint.Port,
			dsnConfig.DBName)
		if len(dsnConfig.Options) != 0 {
			uri = fmt.Sprintf("%s?%s", uri, strings.Join(dsnConfig.Options, "&"))
		}
	case DBTypePostgres:
		uri = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d",
			dsnConfig.Endpoint.Address, dsnConfig.UserName, dsnConfig.Password,
			dsnConfig.DBName, dsnConfig.Endpoint.Port,
		)
		if len(dsnConfig.Options) != 0 {
			uri = fmt.Sprintf("%s %s", uri, strings.Join(dsnConfig.Options, " "))
		}
	}

	return uri
}

// 空logger
type nopLogger struct{}

func (n nopLogger) LogMode(l logger.LogLevel) logger.Interface {
	return n
}
func (n nopLogger) Info(context.Context, string, ...interface{})  {}
func (n nopLogger) Warn(context.Context, string, ...interface{})  {}
func (n nopLogger) Error(context.Context, string, ...interface{}) {}
func (n nopLogger) Trace(ctx context.Context, begin time.Time,
	fc func() (sql string, rowsAffected int64), err error) {
}

// 建立连接
func connectGORM(c *Config, dsnConfig *DSNConfig) (*gorm.DB, error) {
	var dial gorm.Dialector
	switch c.DBType {
	case DBTypeMysql:
		dial = mysql.Open(concatConnectURI(c.DBType, dsnConfig))
	case DBTypePostgres:
		dial = postgres.Open(concatConnectURI(c.DBType, dsnConfig))
	default:
		return nil, fmt.Errorf("unknown db type: %s", c.DBType)
	}

	d, err := gorm.Open(dial, &gorm.Config{Logger: nopLogger{}})
	if err != nil {
		err = errors.WithStack(err)
		return nil, err
	}

	rawDB, err := d.DB()
	if err != nil {
		err = errors.WithStack(err)
		return nil, err
	}

	rawDB.SetMaxOpenConns(c.Active)
	rawDB.SetMaxIdleConns(c.Idle)
	rawDB.SetConnMaxLifetime(time.Duration(c.IdleTimeout)) // todo:超时时间暂时没有配置

	RegisterCustomCallbacks(d, NewHookManager(c.DBType, c.Config, dsnConfig))
	return d, nil
}

// 获取只读索引
func (db *OrmDB) readIndex() int {
	if len(db.read) == 0 {
		return 0
	}
	v := atomic.AddInt64(&db.idx, 1) % int64(len(db.read))
	atomic.StoreInt64(&db.idx, v)
	return int(v)
}

// Ping指定连接
func (db *OrmDB) ping(c context.Context, now *gorm.DB) (err error) {
	_, c, cancel := db.conf.ExecTimeout.Shrink(c)
	rawDB, err := now.DB()
	if err != nil {
		err = errors.WithStack(err)
		return err
	}
	err = rawDB.PingContext(c)
	cancel()
	if err != nil {
		err = errors.WithStack(err)
	}
	return
}

// 获取当前连接
func (db *OrmDB) getCurrentDB(isReadOnly bool) *gorm.DB {
	if isReadOnly {
		return db.ReadOnly()
	}
	return db.DB
}
