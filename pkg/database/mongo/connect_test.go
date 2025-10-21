package mongo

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
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type unitUser struct {
	ID            primitive.ObjectID `bson:"_id" json:"_id"`
	Description   null.String        `bson:"description" json:"description"`
	CreatedAt     *time.Time         `bson:"create_time" json:"create_time"`
	UpdatedAt     *time.Time         `bson:"update_time" json:"update_time"`
	DeletedAt     *time.Time         `bson:"delete_time" json:"delete_time"`
	Name          string             `bson:"name" json:"name"`
	FollowerTotal int                `bson:"follower_total" json:"follower_total"`
}

func (*unitUser) TableName() string {
	return "user"
}

var databaseCases = []test.SyncUnitCase{
	{
		Name: "normal",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "mongdb normal")

			c := NewMongo(&globalConfig)
			defer c.Close(ctx)

			now := time.Now()
			userName := fmt.Sprintf("database-normal-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}
			res, err := c.Connection().
				Database("unit").
				Collection(u.TableName()).
				InsertOne(ctx, u)
			assert.NoError(t, err)
			assert.Equal(t, u.ID, res.InsertedID)
			defer func() {
				_, err = c.Connection().
					Database("unit").
					Collection(u.TableName()).
					DeleteOne(ctx, bson.M{
						"_id": res.InsertedID,
					})
				assert.NoError(t, err)
			}()

			find := new(unitUser)
			err = c.Connection().
				Database("unit").
				Collection(u.TableName()).
				FindOne(ctx, bson.M{
					"_id": res.InsertedID,
				}).
				Decode(find)
			assert.NoError(t, err)
			assert.Equal(t, u.Description, find.Description)
			assert.Equal(t, u.Name, find.Name)

			find = new(unitUser)
			err = c.Connection().
				Collection(u.TableName()).
				FindOne(ctx, bson.M{
					"_id": res.InsertedID,
				}).
				Decode(find)
			assert.Error(t, err)
		},
	},
}

var transactionCases = []test.SyncUnitCase{
	{
		Name: "normal",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}

			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "mongdb normal")

			c := NewMongo(&globalConfig)
			defer c.Close(ctx)

			_, err := c.Connection().
				Transaction(ctx, func(con *Connection, ctx mongo.SessionContext) (interface{}, error) {
					now := time.Now()
					userName := fmt.Sprintf("transaction-normal-%d", time.Now().UnixNano())
					u := &unitUser{
						ID:            primitive.NewObjectID(),
						CreatedAt:     &now,
						UpdatedAt:     &now,
						DeletedAt:     &now,
						Name:          userName,
						FollowerTotal: 10,
						Description:   null.StringFrom("some test"),
					}

					res, err := con.Collection(u.TableName()).
						InsertOne(ctx, u)
					if err != nil {
						return nil, err
					}
					assert.Equal(t, u.ID, res.InsertedID)

					find := new(unitUser)
					err = con.Collection(u.TableName()).
						FindOne(ctx, bson.M{
							"_id": res.InsertedID,
						}).
						Decode(find)
					if err != nil {
						return nil, err
					}
					assert.Equal(t, u.Description, find.Description)
					assert.Equal(t, u.Name, find.Name)

					_, err = con.Collection(u.TableName()).
						DeleteOne(ctx, bson.M{
							"_id": res.InsertedID,
						})
					if err != nil {
						return nil, err
					}

					return nil, nil
				})
			assert.NoError(t, err)
		},
	},
	{
		Name: "rollback-error",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}

			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "mongdb normal")

			c := NewMongo(&globalConfig)
			defer c.Close(ctx)

			now := time.Now()
			userName := fmt.Sprintf("transaction-rollback-error-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}

			_, err := c.Connection().
				Transaction(ctx, func(con *Connection, ctx mongo.SessionContext) (interface{}, error) {
					res, err := con.Collection(u.TableName()).
						InsertOne(ctx, u)
					if err != nil {
						return nil, err
					}
					assert.Equal(t, u.ID, res.InsertedID)

					find := new(unitUser)
					err = con.Collection(u.TableName()).
						FindOne(ctx, bson.M{
							"_id": primitive.NilObjectID,
						}).
						Decode(find)
					if err != nil {
						return nil, err
					}
					assert.Equal(t, find.Description, u.Description)

					return nil, nil
				})
			assert.Error(t, err)
			assert.Equal(t, mongo.ErrNoDocuments.Error(), err.Error())

			find := new(unitUser)
			err = c.Collection(u.TableName()).
				FindOne(ctx, bson.M{
					"_id": u.ID,
				}).
				Decode(find)
			assert.Error(t, err)
			assert.Equal(t, mongo.ErrNoDocuments.Error(), err.Error())
		},
	},
	{
		Name: "rollback-panic",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}

			ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "mongdb normal")

			c := NewMongo(&globalConfig)
			defer c.Close(ctx)

			now := time.Now()
			userName := fmt.Sprintf("transaction-rollback-panic-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}

			assert.Panics(t, func() {
				_, _ = c.Connection().
					Transaction(ctx, func(con *Connection, ctx mongo.SessionContext) (interface{}, error) {
						res, err := con.Collection(u.TableName()).
							InsertOne(ctx, u)
						if err != nil {
							return nil, err
						}
						assert.Equal(t, u.ID, res.InsertedID)

						panic("some error")
					})
			})

			find := new(unitUser)
			err := c.Collection(u.TableName()).
				FindOne(ctx, bson.M{
					"_id": u.ID,
				}).
				Decode(find)
			assert.Error(t, err)
			assert.Equal(t, mongo.ErrNoDocuments.Error(), err.Error())
		},
	},
}

func TestConnect(t *testing.T) {
	t.Run("Database", func(t *testing.T) {
		test.RunSyncCases(t, databaseCases...)
	})

	t.Run("Transaction", func(t *testing.T) {
		test.RunSyncCases(t, transactionCases...)
	})
}
