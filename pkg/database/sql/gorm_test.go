package sql

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gitlab.qomolo.com/changqing.ye/zeus/internal"
	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/null"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
	"gorm.io/gorm"
)

type unitUser struct {
	ID            int         `json:"id" gorm:"primary_key;column:id"`
	CreatedAt     *time.Time  `json:"create_time" gorm:"column:create_time"`
	UpdatedAt     *time.Time  `json:"update_time" gorm:"column:update_time"`
	DeletedAt     *time.Time  `json:"delete_time" gorm:"column:delete_time"`
	Name          string      `json:"name" gorm:"column:name"`
	FollowerTotal int         `json:"follower_total" gorm:"column:follower_total"`
	Description   null.String `json:"description" gorm:"column:description"`
	Email         []byte      `json:"email" gorm:"column:email"`
}

func (*unitUser) TableName() string {
	return "user"
}

var cloneCases = []test.SyncUnitCase{
	{
		Name: "normal",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			cloneClient := c.Clone(c.DB, c.read)
			assert.Equal(t, c.conf, cloneClient.conf)
			assert.Equal(t, c.DB, cloneClient.DB)
			assert.Equal(t, c.read, cloneClient.read)
			assert.Equal(t, int64(0), cloneClient.idx)
		},
	},
	{
		Name: "postgres normal",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			cloneClient := c.Clone(c.DB, c.read)
			assert.Equal(t, c.conf, cloneClient.conf)
			assert.Equal(t, c.DB, cloneClient.DB)
			assert.Equal(t, c.read, cloneClient.read)
			assert.Equal(t, int64(0), cloneClient.idx)
		},
	},
}

var pingCases = []test.SyncUnitCase{
	{
		Name: "normal",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			err := c.Ping(context.Background())
			assert.NoError(t, err)
		},
	},
	{
		Name: "write disconnect",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			// 断网
			_ = toxiProxy.Disable()
			time.Sleep(time.Second)
			defer func() {
				_ = toxiProxy.Enable()
				time.Sleep(time.Second)
			}()

			err := c.Ping(context.Background())
			assert.Error(t, err)
		},
	},
	{
		Name: "read disconnect",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			// 断网
			_ = toxiReadProxy.Disable()
			time.Sleep(time.Second)
			defer func() {
				_ = toxiReadProxy.Enable()
				time.Sleep(time.Second)
			}()

			err := c.Ping(context.Background())
			assert.Error(t, err)
		},
	},
	{
		Name: "postgres normal",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			err := c.Ping(context.Background())
			assert.NoError(t, err)
		},
	},
	{
		Name: "postgres write disconnect",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			// 断网
			_ = toxiProxyPostgres.Disable()
			time.Sleep(time.Second)
			defer func() {
				_ = toxiProxyPostgres.Enable()
				time.Sleep(time.Second)
			}()

			err := c.Ping(context.Background())
			assert.Error(t, err)
		},
	},
	{
		Name: "postgres read disconnect",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			// 断网
			_ = toxiReadProxyPostgres.Disable()
			time.Sleep(time.Second)
			defer func() {
				_ = toxiReadProxyPostgres.Enable()
				time.Sleep(time.Second)
			}()

			err := c.Ping(context.Background())
			assert.Error(t, err)
		},
	},
}

var simpleCases = []test.SyncUnitCase{
	{
		Name: "Context",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			ctx := c.Context(context.Background()).Statement.Context
			assert.Equal(t, context.Background(), ctx)
		},
	},
	{
		Name: "DataSource",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			t.Run("write", func(t *testing.T) {
				db := c.DataSource(context.Background(), false)
				expectedDB, err := c.DB.DB()
				assert.Nil(t, err)
				actualDB, err := db.DB()
				assert.Nil(t, err)
				assert.Equal(t, expectedDB, actualDB)
				ctx := db.Statement.Context
				assert.Equal(t, context.Background(), ctx)
			})

			t.Run("read", func(t *testing.T) {
				db := c.DataSource(context.Background(), true)
				expectedDB, err := c.read[0].DB()
				assert.Nil(t, err)
				actualDB, err := db.DB()
				assert.Nil(t, err)
				assert.Equal(t, expectedDB, actualDB)
				ctx := db.Statement.Context
				assert.Equal(t, context.Background(), ctx)
			})
		},
	},
	{
		Name: "Model",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			u := &unitUser{}
			db := c.Model(context.Background(), u)
			assert.Equal(t, u, db.Statement.Model)
			expectedDB, err := c.DB.DB()
			assert.Nil(t, err)
			actualDB, err := db.DB()
			assert.Nil(t, err)
			assert.Equal(t, expectedDB, actualDB)
			ctx := db.Statement.Context
			assert.Equal(t, context.Background(), ctx)
		},
	},
	{
		Name: "Table",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			u := &unitUser{}
			db := c.Table(context.Background(), u.TableName())
			assert.Nil(t, db.Statement.Model)
			expectedDB, err := c.DB.DB()
			assert.Nil(t, err)
			actualDB, err := db.DB()
			assert.Nil(t, err)
			assert.Equal(t, expectedDB, actualDB)
			ctx := db.Statement.Context
			assert.Equal(t, context.Background(), ctx)
		},
	},
	{
		Name: "ReadOnlyModel",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			u := &unitUser{}
			db := c.ReadOnlyModel(context.Background(), u)
			assert.Equal(t, u, db.Statement.Model)
			expectedDB, err := c.read[0].DB()
			assert.Nil(t, err)
			actualDB, err := db.DB()
			assert.Nil(t, err)
			assert.Equal(t, expectedDB, actualDB)
			ctx := db.Statement.Context
			assert.Equal(t, context.Background(), ctx)
		},
	},
	{
		Name: "ReadOnlyTable",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			u := &unitUser{}
			db := c.ReadOnlyTable(context.Background(), u.TableName())
			assert.Nil(t, db.Statement.Model)
			expectedDB, err := c.read[0].DB()
			assert.Nil(t, err)
			actualDB, err := db.DB()
			assert.Nil(t, err)
			assert.Equal(t, expectedDB, actualDB)
			ctx := db.Statement.Context
			assert.Equal(t, context.Background(), ctx)
		},
	},
	{
		Name: "Update",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			userName := fmt.Sprintf("update-normal-%d", time.Now().UnixNano())
			u := &unitUser{
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("test user"),
				Email:         []byte("xxx@xxx.com"),
			}
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			err := c.Table(ctx, u.TableName()).
				Create(u).
				Error
			assert.NoError(t, err)
			defer func() {
				err = c.Table(ctx, u.TableName()).
					Unscoped().
					Where("name = ?", userName).
					Delete(&unitUser{}).
					Error
				assert.NoError(t, err)
			}()

			res := new(unitUser)
			err = c.ReadOnlyTable(ctx, res.TableName()).
				Where("name = ?", userName).
				First(res).
				Error
			assert.NoError(t, err)
			assert.Equal(t, u.Name, res.Name)
			assert.Equal(t, u.FollowerTotal, res.FollowerTotal)
			assert.Equal(t, u.Description.ValueOrZero(), res.Description.ValueOrZero())
			assert.Equal(t, string(u.Email), string(res.Email))

			newFollowerTotal := 5
			err = c.Table(ctx, u.TableName()).
				Where("name = ?", userName).
				Update("follower_total", newFollowerTotal).
				Error
			assert.NoError(t, err)

			res = new(unitUser)
			err = c.ReadOnlyTable(ctx, res.TableName()).
				Where("name = ?", userName).
				First(res).
				Error
			assert.NoError(t, err)
			assert.Equal(t, newFollowerTotal, res.FollowerTotal)
		},
	},
	{
		Name: "Count",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			userName := fmt.Sprintf("count-normal-%d", time.Now().UnixNano())
			u := &unitUser{
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("test user"),
				Email:         []byte("xxx@xxx.com"),
			}

			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			err := c.Table(ctx, u.TableName()).
				Create(u).
				Error
			assert.NoError(t, err)
			defer func() {
				err = c.Table(ctx, u.TableName()).
					Unscoped().
					Where("name = ?", userName).
					Delete(&unitUser{}).
					Error
				assert.NoError(t, err)
			}()

			t.Run("zeus", func(t *testing.T) {
				var res int64
				err = c.ReadOnlyTable(ctx, u.TableName()).
					Where("name = ?", userName).
					Count(&res).
					Error
				assert.NoError(t, err)
				assert.Equal(t, int64(1), res)
			})

			t.Run("gorm", func(t *testing.T) {
				var res int64
				err = c.DB.Table(u.TableName()).
					Where("name = ?", userName).
					Count(&res).
					Error
				assert.NoError(t, err)
				assert.Equal(t, int64(1), res)
			})
		},
	},
	{
		Name: "postgres Context",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			ctx := c.Context(context.Background()).Statement.Context
			assert.Equal(t, context.Background(), ctx)
		},
	},
	{
		Name: "postgres DataSource",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			t.Run("write", func(t *testing.T) {
				db := c.DataSource(context.Background(), false)
				expectedDB, err := c.DB.DB()
				assert.Nil(t, err)
				actualDB, err := db.DB()
				assert.Nil(t, err)
				assert.Equal(t, expectedDB, actualDB)
				ctx := db.Statement.Context
				assert.Equal(t, context.Background(), ctx)
			})

			t.Run("read", func(t *testing.T) {
				db := c.DataSource(context.Background(), true)
				expectedDB, err := c.read[0].DB()
				assert.Nil(t, err)
				actualDB, err := db.DB()
				assert.Nil(t, err)
				assert.Equal(t, expectedDB, actualDB)
				ctx := db.Statement.Context
				assert.Equal(t, context.Background(), ctx)
			})
		},
	},
	{
		Name: "postgres Model",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			u := &unitUser{}
			db := c.Model(context.Background(), u)
			assert.Equal(t, u, db.Statement.Model)
			expectedDB, err := c.DB.DB()
			assert.Nil(t, err)
			actualDB, err := db.DB()
			assert.Nil(t, err)
			assert.Equal(t, expectedDB, actualDB)
			ctx := db.Statement.Context
			assert.Equal(t, context.Background(), ctx)
		},
	},
	{
		Name: "postgres Table",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			u := &unitUser{}
			db := c.Table(context.Background(), u.TableName())
			assert.Nil(t, db.Statement.Model)
			expectedDB, err := c.DB.DB()
			assert.Nil(t, err)
			actualDB, err := db.DB()
			assert.Nil(t, err)
			assert.Equal(t, expectedDB, actualDB)
			ctx := db.Statement.Context
			assert.Equal(t, context.Background(), ctx)
		},
	},
	{
		Name: "postgres ReadOnlyModel",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			u := &unitUser{}
			db := c.ReadOnlyModel(context.Background(), u)
			assert.Equal(t, u, db.Statement.Model)
			expectedDB, err := c.read[0].DB()
			assert.Nil(t, err)
			actualDB, err := db.DB()
			assert.Nil(t, err)
			assert.Equal(t, expectedDB, actualDB)
			ctx := db.Statement.Context
			assert.Equal(t, context.Background(), ctx)
		},
	},
	{
		Name: "postgres ReadOnlyTable",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			u := &unitUser{}
			db := c.ReadOnlyTable(context.Background(), u.TableName())
			assert.Nil(t, db.Statement.Model)
			expectedDB, err := c.read[0].DB()
			assert.Nil(t, err)
			actualDB, err := db.DB()
			assert.Nil(t, err)
			assert.Equal(t, expectedDB, actualDB)
			ctx := db.Statement.Context
			assert.Equal(t, context.Background(), ctx)
		},
	},
	{
		Name: "postgres Update",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			userName := fmt.Sprintf("update-normal-%d", time.Now().UnixNano())
			u := &unitUser{
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("test user"),
				Email:         []byte("xxx@xxx.com"),
			}
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			err := c.Table(ctx, u.TableName()).
				Create(u).
				Error
			assert.NoError(t, err)
			defer func() {
				err = c.Table(ctx, u.TableName()).
					Unscoped().
					Where("name = ?", userName).
					Delete(&unitUser{}).
					Error
				assert.NoError(t, err)
			}()

			res := new(unitUser)
			err = c.ReadOnlyTable(ctx, res.TableName()).
				Where("name = ?", userName).
				First(res).
				Error
			assert.NoError(t, err)
			assert.Equal(t, u.Name, res.Name)
			assert.Equal(t, u.FollowerTotal, res.FollowerTotal)
			assert.Equal(t, u.Description.ValueOrZero(), res.Description.ValueOrZero())
			assert.Equal(t, string(u.Email), string(res.Email))

			newFollowerTotal := 5
			err = c.Table(ctx, u.TableName()).
				Where("name = ?", userName).
				Update("follower_total", newFollowerTotal).
				Error
			assert.NoError(t, err)

			res = new(unitUser)
			err = c.ReadOnlyTable(ctx, res.TableName()).
				Where("name = ?", userName).
				First(res).
				Error
			assert.NoError(t, err)
			assert.Equal(t, newFollowerTotal, res.FollowerTotal)
		},
	},
	{
		Name: "postgres Count",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			userName := fmt.Sprintf("count-normal-%d", time.Now().UnixNano())
			u := &unitUser{
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("test user"),
				Email:         []byte("xxx@xxx.com"),
			}

			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			err := c.Table(ctx, u.TableName()).
				Create(u).
				Error
			assert.NoError(t, err)
			defer func() {
				err = c.Table(ctx, u.TableName()).
					Unscoped().
					Where("name = ?", userName).
					Delete(&unitUser{}).
					Error
				assert.NoError(t, err)
			}()

			t.Run("zeus", func(t *testing.T) {
				var res int64
				err = c.ReadOnlyTable(ctx, u.TableName()).
					Where("name = ?", userName).
					Count(&res).
					Error
				assert.NoError(t, err)
				assert.Equal(t, int64(1), res)
			})

			t.Run("gorm", func(t *testing.T) {
				var res int64
				err = c.DB.Table(u.TableName()).
					Where("name = ?", userName).
					Count(&res).
					Error
				assert.NoError(t, err)
				assert.Equal(t, int64(1), res)
			})
		},
	},
}

var rawCases = []test.SyncUnitCase{
	{
		Name: "normal",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()

			userName := fmt.Sprintf("raw-normal-%d", time.Now().UnixNano())
			u := &unitUser{
				Name:  userName,
				Email: []byte{0, 7},
			}
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			err := c.Table(ctx, u.TableName()).
				Create(u).
				Error
			assert.NoError(t, err)
			defer func() {
				err = c.Table(ctx, u.TableName()).
					Unscoped().
					Where("name = ?", userName).
					Delete(&unitUser{}).
					Error
				assert.NoError(t, err)
			}()

			res := new(unitUser)
			err = c.Raw(ctx, "SELECT name FROM user WHERE name = ?", userName).
				Scan(res).
				Error
			assert.NoError(t, err)
			assert.Equal(t, u.Name, res.Name)
		},
	},
	{
		Name: "postgres normal",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()

			userName := fmt.Sprintf("raw-normal-%d", time.Now().UnixNano())
			u := &unitUser{
				Name: userName,
			}
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			err := c.Table(ctx, u.TableName()).
				Create(u).
				Error
			assert.NoError(t, err)
			defer func() {
				err = c.Table(ctx, u.TableName()).
					Unscoped().
					Where("name = ?", userName).
					Delete(&unitUser{}).
					Error
				assert.NoError(t, err)
			}()

			res := new(unitUser)
			err = c.Raw(ctx, "SELECT name FROM public.user WHERE name = ?", userName).
				Scan(res).
				Error
			assert.NoError(t, err)
			assert.Equal(t, u.Name, res.Name)
		},
	},
}

var execCases = []test.SyncUnitCase{
	{
		Name: "normal",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			userName := fmt.Sprintf("exec-normal-%d", time.Now().UnixNano())
			err := c.Exec(ctx, "insert into user (name) values (?)", userName).
				Error
			assert.NoError(t, err)
			defer func() {
				err = c.Exec(ctx, "delete from user where name = ?", userName).
					Error
				assert.NoError(t, err)
			}()

			res := new(unitUser)
			err = c.ReadOnlyTable(ctx, res.TableName()).
				Where("name = ?", userName).
				First(res).
				Error
			assert.NoError(t, err)
			assert.Equal(t, userName, res.Name)
		},
	},
	{
		Name: "postgres normal",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			userName := fmt.Sprintf("exec-normal-%d", time.Now().UnixNano())
			err := c.Exec(ctx, "insert into public.user (name) values (?)", userName).
				Error
			assert.NoError(t, err)
			defer func() {
				err = c.Exec(ctx, "delete from public.user where name = ?", userName).
					Error
				assert.NoError(t, err)
			}()

			res := new(unitUser)
			err = c.ReadOnlyTable(ctx, res.TableName()).
				Where("name = ?", userName).
				First(res).
				Error
			assert.NoError(t, err)
			assert.Equal(t, userName, res.Name)
		},
	},
}

var transactionCases = []test.SyncUnitCase{
	{
		Name: "normal",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			userName := fmt.Sprintf("transaction-normal-%d", time.Now().UnixNano())
			u := &unitUser{
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("test user"),
				Email:         []byte("xxx@xxx.com"),
			}
			err := c.Table(ctx, u.TableName()).
				Create(u).
				Error
			assert.NoError(t, err)

			err = c.Transaction(ctx, func(ctx context.Context, tx *OrmDB) error {
				res := new(unitUser)
				err = c.ReadOnlyTable(ctx, res.TableName()).
					Where("name = ?", userName).
					First(res).
					Error
				if err != nil {
					return err
				}
				assert.Equal(t, u.Name, res.Name)
				assert.Equal(t, u.FollowerTotal, res.FollowerTotal)
				assert.Equal(t, u.Description.ValueOrZero(), res.Description.ValueOrZero())
				assert.Equal(t, string(u.Email), string(res.Email))

				err = c.Table(ctx, u.TableName()).
					Unscoped().
					Where("name = ?", userName).
					Delete(&unitUser{}).
					Error
				if err != nil {
					return err
				}
				return nil
			})
			assert.NoError(t, err)
		},
	},
	{
		Name: "rollback-error",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			userName := fmt.Sprintf("transaction-rollback-error-%d", time.Now().UnixNano())
			err := c.Transaction(ctx, func(ctx context.Context, tx *OrmDB) error {
				u := &unitUser{
					Name: userName,
				}
				err := tx.Table(ctx, u.TableName()).
					Create(u).
					Error
				if err != nil {
					return err
				}

				res := new(unitUser)
				err = c.ReadOnlyTable(ctx, res.TableName()).
					Where("name = ?", userName).
					First(res).
					Error
				if err != nil {
					return err
				}
				return nil
			})
			assert.Error(t, err)
			assert.Equal(t, gorm.ErrRecordNotFound.Error(), err.Error())

			res := new(unitUser)
			err = c.ReadOnlyTable(ctx, res.TableName()).
				Where("name = ?", userName).
				First(res).
				Error
			assert.Error(t, err)
			assert.Equal(t, gorm.ErrRecordNotFound.Error(), err.Error())
		},
	},
	{
		Name: "rollback-panic",
		Func: func(t *testing.T) {
			c := NewMySQL(&mysqlConfig)
			defer c.Close()
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			userName := fmt.Sprintf("transaction-rollback-panic-%d", time.Now().UnixNano())
			assert.Panics(t, func() {
				_ = c.Transaction(ctx, func(ctx context.Context, tx *OrmDB) error {
					u := &unitUser{
						Name: userName,
					}
					err := tx.Table(ctx, u.TableName()).
						Create(u).
						Error
					if err != nil {
						return err
					}
					panic("some error")
				})
			})

			res := new(unitUser)
			err := c.ReadOnlyTable(ctx, res.TableName()).
				Where("name = ?", userName).
				First(res).
				Error
			assert.Error(t, err)
			assert.Equal(t, gorm.ErrRecordNotFound.Error(), err.Error())
		},
	},
	{
		Name: "postgres normal",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			userName := fmt.Sprintf("transaction-normal-%d", time.Now().UnixNano())
			u := &unitUser{
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("test user"),
				Email:         []byte("xxx@xxx.com"),
			}
			err := c.Table(ctx, u.TableName()).
				Create(u).
				Error
			assert.NoError(t, err)

			err = c.Transaction(ctx, func(ctx context.Context, tx *OrmDB) error {
				res := new(unitUser)
				err = c.ReadOnlyTable(ctx, res.TableName()).
					Where("name = ?", userName).
					First(res).
					Error
				if err != nil {
					return err
				}
				assert.Equal(t, u.Name, res.Name)
				assert.Equal(t, u.FollowerTotal, res.FollowerTotal)
				assert.Equal(t, u.Description.ValueOrZero(), res.Description.ValueOrZero())
				assert.Equal(t, string(u.Email), string(res.Email))

				err = c.Table(ctx, u.TableName()).
					Unscoped().
					Where("name = ?", userName).
					Delete(&unitUser{}).
					Error
				if err != nil {
					return err
				}
				return nil
			})
			assert.NoError(t, err)
		},
	},
	{
		Name: "postgres rollback-error",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			userName := fmt.Sprintf("transaction-rollback-error-%d", time.Now().UnixNano())
			err := c.Transaction(ctx, func(ctx context.Context, tx *OrmDB) error {
				u := &unitUser{
					Name: userName,
				}
				err := tx.Table(ctx, u.TableName()).
					Create(u).
					Error
				if err != nil {
					return err
				}

				res := new(unitUser)
				err = c.ReadOnlyTable(ctx, res.TableName()).
					Where("name = ?", userName).
					First(res).
					Error
				if err != nil {
					return err
				}
				return nil
			})
			assert.Error(t, err)
			assert.Equal(t, gorm.ErrRecordNotFound.Error(), err.Error())

			res := new(unitUser)
			err = c.ReadOnlyTable(ctx, res.TableName()).
				Where("name = ?", userName).
				First(res).
				Error
			assert.Error(t, err)
			assert.Equal(t, gorm.ErrRecordNotFound.Error(), err.Error())
		},
	},
	{
		Name: "postgres rollback-panic",
		Func: func(t *testing.T) {
			c := NewPostgres(&postgresConfig)
			defer c.Close()
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "gorm normal")

			userName := fmt.Sprintf("transaction-rollback-panic-%d", time.Now().UnixNano())
			assert.Panics(t, func() {
				_ = c.Transaction(ctx, func(ctx context.Context, tx *OrmDB) error {
					u := &unitUser{
						Name: userName,
					}
					err := tx.Table(ctx, u.TableName()).
						Create(u).
						Error
					if err != nil {
						return err
					}
					panic("some error")
				})
			})

			res := new(unitUser)
			err := c.ReadOnlyTable(ctx, res.TableName()).
				Where("name = ?", userName).
				First(res).
				Error
			assert.Error(t, err)
			assert.Equal(t, gorm.ErrRecordNotFound.Error(), err.Error())
		},
	},
}

func TestGormOperation(t *testing.T) {
	t.Run("Clone", func(t *testing.T) {
		test.RunSyncCases(t, cloneCases...)
	})

	t.Run("Ping", func(t *testing.T) {
		test.RunSyncCases(t, pingCases...)
	})

	t.Run("simple method", func(t *testing.T) {
		test.RunSyncCases(t, simpleCases...)
	})

	t.Run("Raw", func(t *testing.T) {
		test.RunSyncCases(t, rawCases...)
	})

	t.Run("Exec", func(t *testing.T) {
		test.RunSyncCases(t, execCases...)
	})

	t.Run("Transaction", func(t *testing.T) {
		test.RunSyncCases(t, transactionCases...)
	})
}
