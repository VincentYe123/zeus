package mongo

import (
	"context"

	"github.com/pkg/errors"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Connection 连接
type Connection struct {
	// mongo客户端
	*mongo.Client
	// 配置文件
	conf *Config
	// 数据库名称
	dbName string
}

// StartSession 开启会话
func (con *Connection) StartSession(opts ...*options.SessionOptions) (mongo.Session, error) {
	// 事务要求必须读primary节点
	readPreference, err := readpref.New(readpref.PrimaryMode)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	opts = append([]*options.SessionOptions{
		options.Session().SetDefaultReadPreference(readPreference),
	}, opts...)
	return con.Client.StartSession(opts...)
}

// Database 设置数据库
// 如切换不同数据库，需要使用admin鉴权
func (con *Connection) Database(name string) *Connection {
	return &Connection{
		Client: con.Client,
		conf:   con.conf,
		dbName: name,
	}
}

// Collection 设置集合
func (con *Connection) Collection(collectionName string, opts ...*options.CollectionOptions) *mongo.Collection {
	return con.Client.Database(con.dbName).Collection(collectionName, opts...)
}

// Transaction 开启事务
func (con *Connection) Transaction(ctx context.Context, callback func(con *Connection, ctx mongo.SessionContext) (interface{}, error),
	opts ...*options.SessionOptions,
) (interface{}, error) {
	session, err := con.StartSession(opts...)
	if err != nil {
		return nil, err
	}
	defer session.EndSession(ctx)

	res, err := session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		return callback(con, sessCtx)
	})

	return res, err
}

// Ping检查
func (con *Connection) ping(ctx context.Context, rp *readpref.ReadPref) (err error) {
	_, execCtx, _ := con.conf.ExecTimeout.Shrink(ctx)
	err = con.Ping(execCtx, rp)
	if err != nil {
		err = errors.WithStack(err)
	}
	return
}
