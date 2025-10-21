package mongo

import (
	"context"
	"fmt"
	"strings"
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
	"go.mongodb.org/mongo-driver/mongo/options"
)

var collectionMethodCases = []test.SyncUnitCase{
	//{
	//	Name: "ExecTimeout",
	//	Func: func(t *testing.T) {
	//		tracer := tracing.GetGlobalTracer()
	//		if tracer == nil || tracer.Tracer == nil {
	//			tracing.New(&globalTraceConfig)
	//			defer tracing.Close()
	//		}
	//		ctx := util.WrapperContextWithTracerSpan(context.Background(),
	//			tracing.GetGlobalTracer(), "mongdb normal")
	//
	//		c := NewMongo(&globalConfig)
	//		defer c.Close(ctx)
	//
	//		now := time.Now()
	//		userName := fmt.Sprintf("ExecTimeout-%d", time.Now().UnixNano())
	//		u := &unitUser{
	//			ID:            primitive.NewObjectID(),
	//			CreatedAt:     &now,
	//			UpdatedAt:     &now,
	//			DeletedAt:     &now,
	//			Name:          userName,
	//			FollowerTotal: 10,
	//			Description:   null.StringFrom("some test"),
	//		}
	//
	//		_, err := c.Collection(u.TableName()).InsertOne(ctx, u)
	//		assert.Error(t, err)
	//		assert.True(t, strings.Contains(err.Error(), context.DeadlineExceeded.Error()))
	//	},
	//},
	//{
	//	Name: "QueryTimeout",
	//	Func: func(t *testing.T) {
	//		tracer := tracing.GetGlobalTracer()
	//		if tracer == nil || tracer.Tracer == nil {
	//			tracing.New(&globalTraceConfig)
	//			defer tracing.Close()
	//		}
	//		ctx := util.WrapperContextWithTracerSpan(context.Background(),
	//			tracing.GetGlobalTracer(), "mongdb normal")
	//
	//		c := NewMongo(&globalConfig)
	//		defer c.Close(ctx)
	//
	//		u := &unitUser{}
	//		err := c.Collection(u.TableName()).
	//			FindOne(ctx, bson.M{
	//				"_id": primitive.NilObjectID,
	//			}).
	//			Decode(u)
	//		assert.Error(t, err)
	//		assert.True(t, strings.Contains(err.Error(), context.DeadlineExceeded.Error()))
	//	},
	//},
	{
		Name: "BulkWrite",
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
			userName := fmt.Sprintf("BulkWrite-%d", time.Now().UnixNano())
			u1 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test 1"),
			}
			u2 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 20,
				Description:   null.StringFrom("some test 2"),
			}
			res, err := c.Collection(u1.TableName()).
				BulkWrite(ctx, []mongo.WriteModel{
					mongo.NewInsertOneModel().SetDocument(u1),
					mongo.NewInsertOneModel().SetDocument(u2),
				})
			assert.NoError(t, err)
			assert.Equal(t, int64(2), res.InsertedCount)
			defer func() {
				r, e := c.Collection(u1.TableName()).
					DeleteMany(ctx, bson.M{
						"name": userName,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(2), r.DeletedCount)
			}()

			count, err := c.Collection(u1.TableName()).
				CountDocuments(ctx, bson.M{
					"name": userName,
				})
			assert.NoError(t, err)
			assert.Equal(t, int64(2), count)
		},
	},
	{
		Name: "InsertMany",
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
			userName := fmt.Sprintf("InsertMany-%d", time.Now().UnixNano())
			u1 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test 1"),
			}
			u2 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 20,
				Description:   null.StringFrom("some test 2"),
			}
			res, err := c.Collection(u1.TableName()).
				InsertMany(ctx, []interface{}{u1, u2})
			assert.NoError(t, err)
			assert.Equal(t, u1.ID, res.InsertedIDs[0])
			assert.Equal(t, u2.ID, res.InsertedIDs[1])
			defer func() {
				r, e := c.Collection(u1.TableName()).
					DeleteMany(ctx, bson.M{
						"name": userName,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(2), r.DeletedCount)
			}()

			count, err := c.Collection(u1.TableName()).
				CountDocuments(ctx, bson.M{
					"name": userName,
				})
			assert.NoError(t, err)
			assert.Equal(t, int64(2), count)
		},
	},
	{
		Name: "UpdateOne",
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
			userName := fmt.Sprintf("UpdateOne-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}
			res, err := c.Collection(u.TableName()).
				InsertOne(ctx, u)
			assert.NoError(t, err)
			assert.Equal(t, u.ID, res.InsertedID)
			defer func() {
				r, e := c.Collection(u.TableName()).
					DeleteOne(ctx, bson.M{
						"_id": res.InsertedID,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(1), r.DeletedCount)
			}()

			find := new(unitUser)
			err = c.Collection(u.TableName()).
				FindOne(ctx, bson.M{
					"_id": u.ID,
				}).
				Decode(find)
			assert.NoError(t, err)
			assert.Equal(t, u.FollowerTotal, find.FollowerTotal)
			assert.Equal(t, u.Name, find.Name)

			followerTotal := u.FollowerTotal + 10
			update, err := c.Collection(u.TableName()).
				UpdateOne(ctx, bson.M{
					"_id": u.ID,
				}, bson.M{
					"$set": bson.M{
						"follower_total": followerTotal,
					},
				})
			assert.NoError(t, err)
			assert.Equal(t, int64(1), update.ModifiedCount)

			find = new(unitUser)
			err = c.Collection(u.TableName()).
				FindOne(ctx, bson.M{
					"_id": u.ID,
				}).
				Decode(find)
			assert.NoError(t, err)
			assert.Equal(t, followerTotal, find.FollowerTotal)
		},
	},
	{
		Name: "UpdateMany",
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
			userName := fmt.Sprintf("UpdateMany-%d", time.Now().UnixNano())
			u1 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("UpdateMany"),
			}
			u2 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 20,
				Description:   null.StringFrom("UpdateMany"),
			}
			res, err := c.Collection(u1.TableName()).
				InsertMany(ctx, []interface{}{u1, u2})
			assert.NoError(t, err)
			assert.Equal(t, u1.ID, res.InsertedIDs[0])
			assert.Equal(t, u2.ID, res.InsertedIDs[1])
			defer func() {
				r, e := c.Collection(u1.TableName()).
					DeleteMany(ctx, bson.M{
						"name": userName,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(2), r.DeletedCount)
			}()

			count, err := c.Collection(u1.TableName()).
				CountDocuments(ctx, bson.M{
					"description": u1.Description,
				})
			assert.NoError(t, err)
			assert.Equal(t, int64(2), count)

			description := time.Now().String()
			update, err := c.Collection(u1.TableName()).
				UpdateMany(ctx, bson.M{
					"name": userName,
				}, bson.M{
					"$set": bson.M{
						"description": description,
					},
				})
			assert.NoError(t, err)
			assert.Equal(t, int64(2), update.ModifiedCount)

			count, err = c.Collection(u1.TableName()).
				CountDocuments(ctx, bson.M{
					"description": u1.Description,
				})
			assert.NoError(t, err)
			assert.Equal(t, int64(0), count)

			count, err = c.Collection(u1.TableName()).
				CountDocuments(ctx, bson.M{
					"description": description,
				})
			assert.NoError(t, err)
			assert.Equal(t, int64(2), count)
		},
	},
	{
		Name: "ReplaceOne",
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
			userName := fmt.Sprintf("ReplaceOne-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}
			res, err := c.Collection(u.TableName()).
				InsertOne(ctx, u)
			assert.NoError(t, err)
			assert.Equal(t, u.ID, res.InsertedID)
			defer func() {
				r, e := c.Collection(u.TableName()).
					DeleteOne(ctx, bson.M{
						"_id": res.InsertedID,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(1), r.DeletedCount)
			}()

			find := new(unitUser)
			err = c.Collection(u.TableName()).
				FindOne(ctx, bson.M{
					"_id": u.ID,
				}).
				Decode(find)
			assert.NoError(t, err)
			assert.Equal(t, u.FollowerTotal, find.FollowerTotal)
			assert.Equal(t, u.Name, find.Name)

			beforeTotal := u.FollowerTotal
			u.FollowerTotal += 10
			update, err := c.Collection(u.TableName()).
				ReplaceOne(ctx, bson.M{
					"_id": u.ID,
				}, u)
			assert.NoError(t, err)
			assert.Equal(t, int64(1), update.ModifiedCount)

			find = new(unitUser)
			err = c.Collection(u.TableName()).
				FindOne(ctx, bson.M{
					"_id": u.ID,
				}).
				Decode(find)
			assert.NoError(t, err)
			assert.NotEqual(t, beforeTotal, find.FollowerTotal)
			assert.Equal(t, u.FollowerTotal, find.FollowerTotal)
		},
	},
	{
		Name: "EstimatedDocumentCount",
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
			userName := fmt.Sprintf("EstimatedDocumentCount-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}
			res, err := c.Collection(u.TableName()).
				InsertOne(ctx, u)
			assert.NoError(t, err)
			assert.Equal(t, u.ID, res.InsertedID)
			defer func() {
				r, e := c.Collection(u.TableName()).
					DeleteOne(ctx, bson.M{
						"_id": res.InsertedID,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(1), r.DeletedCount)
			}()

			count, err := c.Collection(u.TableName()).
				EstimatedDocumentCount(ctx)
			assert.NoError(t, err)
			assert.GreaterOrEqual(t, count, int64(1))
		},
	},
	{
		Name: "Distinct",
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
			userName := fmt.Sprintf("Distinct-%d", time.Now().UnixNano())
			u1 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test 1"),
			}
			u2 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 20,
				Description:   null.StringFrom("some test 2"),
			}
			res, err := c.Collection(u1.TableName()).
				InsertMany(ctx, []interface{}{u1, u2})
			assert.NoError(t, err)
			assert.Equal(t, u1.ID, res.InsertedIDs[0])
			assert.Equal(t, u2.ID, res.InsertedIDs[1])
			defer func() {
				r, e := c.Collection(u1.TableName()).
					DeleteMany(ctx, bson.M{
						"name": userName,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(2), r.DeletedCount)
			}()

			data, err := c.Collection(u1.TableName()).
				Distinct(ctx, "_id", bson.M{
					"name": userName,
				})
			assert.NoError(t, err)
			assert.Equal(t, 2, len(data))
			assert.Equal(t, u1.ID, data[0])
			assert.Equal(t, u2.ID, data[1])
		},
	},
	{
		Name: "FindOneAndDelete",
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
			userName := fmt.Sprintf("FindOneAndDelete-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}
			res, err := c.Collection(u.TableName()).
				InsertOne(ctx, u)
			assert.NoError(t, err)
			assert.Equal(t, u.ID, res.InsertedID)

			find := new(unitUser)
			err = c.Collection(u.TableName()).
				FindOneAndDelete(ctx, bson.M{
					"_id": u.ID,
				}).
				Decode(find)
			assert.NoError(t, err)
			assert.Equal(t, u.Name, find.Name)

			find = new(unitUser)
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
		Name: "FindOneAndUpdate",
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
			userName := fmt.Sprintf("FindOneAndUpdate-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}
			res, err := c.Collection(u.TableName()).
				InsertOne(ctx, u)
			assert.NoError(t, err)
			assert.Equal(t, u.ID, res.InsertedID)
			defer func() {
				r, e := c.Collection(u.TableName()).
					DeleteOne(ctx, bson.M{
						"_id": res.InsertedID,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(1), r.DeletedCount)
			}()

			description := time.Now().String()
			find := new(unitUser)
			err = c.Collection(u.TableName()).
				FindOneAndUpdate(ctx, bson.M{
					"_id": u.ID,
				}, bson.M{
					"$set": bson.M{
						"description": description,
					},
				}).
				Decode(find)
			assert.NoError(t, err)
			assert.Equal(t, u.Name, find.Name)
			assert.Equal(t, u.Description, find.Description)

			find = new(unitUser)
			err = c.Collection(u.TableName()).
				FindOne(ctx, bson.M{
					"_id": u.ID,
				}).
				Decode(find)
			assert.NoError(t, err)
			assert.Equal(t, u.Name, find.Name)
			assert.Equal(t, description, find.Description.ValueOrZero())
		},
	},
	{
		Name: "FindOneAndReplace",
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
			userName := fmt.Sprintf("FindOneAndReplace-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}
			res, err := c.Collection(u.TableName()).
				InsertOne(ctx, u)
			assert.NoError(t, err)
			assert.Equal(t, u.ID, res.InsertedID)
			defer func() {
				r, e := c.Collection(u.TableName()).
					DeleteOne(ctx, bson.M{
						"_id": res.InsertedID,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(1), r.DeletedCount)
			}()

			beforeTotal := u.FollowerTotal
			u.FollowerTotal += 10
			find := new(unitUser)
			err = c.Collection(u.TableName()).
				FindOneAndReplace(ctx, bson.M{
					"_id": u.ID,
				}, u).
				Decode(find)
			assert.NoError(t, err)
			assert.Equal(t, u.Name, find.Name)
			assert.Equal(t, beforeTotal, find.FollowerTotal)

			find = new(unitUser)
			err = c.Collection(u.TableName()).
				FindOne(ctx, bson.M{
					"_id": u.ID,
				}).
				Decode(find)
			assert.NoError(t, err)
			assert.Equal(t, u.Name, find.Name)
			assert.NotEqual(t, beforeTotal, find.FollowerTotal)
			assert.Equal(t, u.FollowerTotal, find.FollowerTotal)
		},
	},
}

var aggregateCases = []test.SyncUnitCase{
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
			userName := fmt.Sprintf("Aggregate-normal-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}
			res, err := c.Collection(u.TableName()).InsertOne(ctx, u)
			assert.NoError(t, err)
			assert.Equal(t, u.ID, res.InsertedID)
			defer func() {
				r, e := c.Collection(u.TableName()).DeleteOne(ctx, bson.M{"_id": res.InsertedID})
				assert.NoError(t, e)
				assert.Equal(t, int64(1), r.DeletedCount)
			}()

			list := make([]map[string]interface{}, 0)
			cur, err := c.Collection(u.TableName()).
				Aggregate(ctx, bson.A{
					bson.M{
						"$match": bson.M{
							"_id": res.InsertedID,
						},
					},
					bson.M{
						"$group": bson.M{
							"_id": bson.M{
								"name": "$name",
							},
							"doc": bson.M{
								"$first": "$$ROOT",
							},
						},
					},
					bson.M{
						"$replaceRoot": bson.M{
							"newRoot": "$doc",
						},
					},
				})
			assert.NoError(t, err)

			err = cur.All(ctx, &list)
			assert.NoError(t, err)
			assert.Equal(t, 1, len(list))
			assert.Equal(t, u.Name, list[0]["name"])
			assert.Equal(t, u.ID, list[0]["_id"])
		},
	},
	{
		Name: "error",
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
			userName := fmt.Sprintf("Aggregate-error-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}
			res, err := c.Collection(u.TableName()).InsertOne(ctx, u)
			assert.NoError(t, err)
			assert.Equal(t, u.ID, res.InsertedID)
			defer func() {
				r, e := c.Collection(u.TableName()).
					DeleteOne(ctx, bson.M{
						"_id": res.InsertedID,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(1), r.DeletedCount)
			}()

			_, err = c.Collection(u.TableName()).
				Aggregate(ctx, bson.A{
					bson.M{
						"$match": bson.M{
							"_id": res.InsertedID,
						},
					},
					bson.M{
						"$group": bson.M{
							"_id": bson.M{
								"name": "$name",
							},
							"doc": bson.M{
								"$first": "$$ROOT",
							},
						},
					},
					bson.M{
						"$replaceRoot": bson.M{
							"newRoot": "$abc",
						},
					},
				})
			assert.Error(t, err)
		},
	},
}

var findCases = []test.SyncUnitCase{
	{
		Name: "Find-normal",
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
			userName := fmt.Sprintf("Find-normal-%d", time.Now().UnixNano())
			u1 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test 1"),
			}
			u2 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 20,
				Description:   null.StringFrom("some test 2"),
			}
			res, err := c.Collection(u1.TableName()).
				InsertMany(ctx, []interface{}{u1, u2})
			assert.NoError(t, err)
			assert.Equal(t, u1.ID, res.InsertedIDs[0])
			assert.Equal(t, u2.ID, res.InsertedIDs[1])
			defer func() {
				r, e := c.Collection(u1.TableName()).
					DeleteMany(ctx, bson.M{
						"name": userName,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(2), r.DeletedCount)
			}()

			data := make([]*unitUser, 0)
			cur, err := c.Collection(u1.TableName()).
				Find(ctx, bson.M{
					"name": userName,
				}, &options.FindOptions{
					Sort: bson.M{
						"_id": 1,
					},
				})
			assert.NoError(t, err)

			err = cur.All(ctx, &data)
			assert.NoError(t, err)
			assert.Equal(t, 2, len(data))
			assert.Equal(t, u1.ID, data[0].ID)
			assert.Equal(t, u2.ID, data[1].ID)
		},
	},
	{
		Name: "Find-error",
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
			userName := fmt.Sprintf("Find-error-%d", time.Now().UnixNano())
			u1 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test 1"),
			}
			u2 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 20,
				Description:   null.StringFrom("some test 2"),
			}
			res, err := c.Collection(u1.TableName()).
				InsertMany(ctx, []interface{}{u1, u2})
			assert.NoError(t, err)
			assert.Equal(t, u1.ID, res.InsertedIDs[0])
			assert.Equal(t, u2.ID, res.InsertedIDs[1])
			defer func() {
				r, e := c.Collection(u1.TableName()).
					DeleteMany(ctx, bson.M{
						"name": userName,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(2), r.DeletedCount)
			}()

			_, err = c.Collection(u1.TableName()).
				Find(ctx, bson.M{
					"name": userName,
				}, &options.FindOptions{
					Sort: bson.M{
						"_id": "abc",
					},
				})
			assert.Error(t, err)
			assert.True(t, strings.Contains(err.Error(), "Illegal key in $sort specification"))
		},
	},
	{
		Name: "FindPage-normal",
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
			userName := fmt.Sprintf("FindPage-normal-%d", time.Now().UnixNano())
			u1 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test 1"),
			}
			u2 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 20,
				Description:   null.StringFrom("some test 2"),
			}
			res, err := c.Collection(u1.TableName()).
				InsertMany(ctx, []interface{}{u1, u2})
			assert.NoError(t, err)
			assert.Equal(t, u1.ID, res.InsertedIDs[0])
			assert.Equal(t, u2.ID, res.InsertedIDs[1])
			defer func() {
				r, e := c.Collection(u1.TableName()).
					DeleteMany(ctx, bson.M{
						"name": userName,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(2), r.DeletedCount)
			}()

			data := make([]*unitUser, 0)
			Limit := int64(1)
			Skip := int64(1 * 1)
			cur, err := c.Collection(u1.TableName()).
				Find(ctx, bson.M{
					"name": userName,
				}, &options.FindOptions{
					Sort: bson.M{
						"_id": 1,
					},
				}, &options.FindOptions{
					Limit: &Limit,
					Skip:  &Skip,
				})
			assert.NoError(t, err)

			err = cur.All(ctx, &data)
			assert.NoError(t, err)
			assert.Equal(t, 1, len(data))
			assert.Equal(t, u2.ID, data[0].ID)
		},
	},
	{
		Name: "FindPage-error",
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
			userName := fmt.Sprintf("FindPage-error-%d", time.Now().UnixNano())
			u1 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test 1"),
			}
			u2 := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 20,
				Description:   null.StringFrom("some test 2"),
			}
			res, err := c.Collection(u1.TableName()).
				InsertMany(ctx, []interface{}{u1, u2})
			assert.NoError(t, err)
			assert.Equal(t, u1.ID, res.InsertedIDs[0])
			assert.Equal(t, u2.ID, res.InsertedIDs[1])
			defer func() {
				r, e := c.Collection(u1.TableName()).
					DeleteMany(ctx, bson.M{
						"name": userName,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(2), r.DeletedCount)
			}()

			Limit := int64(10)
			Skip := int64(-1 * 10)
			_, err = c.Collection(u1.TableName()).
				Find(ctx, bson.M{
					"name": userName,
				}, &options.FindOptions{
					Sort: bson.M{
						"_id": 1,
					},
				}, &options.FindOptions{
					Limit: &Limit,
					Skip:  &Skip,
				})
			assert.Error(t, err)
		},
	},
}

var watchCases = []test.SyncUnitCase{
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
			userName := fmt.Sprintf("Watch-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}

			watch, err := c.Collection(u.TableName()).
				Watch(ctx, bson.A{
					bson.M{
						"$match": bson.M{
							"operationType": "insert",
						},
					},
				}, options.ChangeStream().SetFullDocument(options.UpdateLookup))
			assert.NoError(t, err)
			defer watch.Close(ctx)

			res, err := c.Collection(u.TableName()).
				InsertOne(ctx, u)
			assert.NoError(t, err)
			assert.Equal(t, u.ID, res.InsertedID)
			defer func() {
				r, e := c.Collection(u.TableName()).
					DeleteOne(ctx, bson.M{
						"_id": res.InsertedID,
					})
				assert.NoError(t, e)
				assert.Equal(t, int64(1), r.DeletedCount)
			}()

			ok := watch.Next(ctx)
			assert.True(t, ok)
			find := new(unitUser)
			doc := watch.Current.Lookup("fullDocument").Document()
			err = bson.Unmarshal(doc, find)
			assert.NoError(t, err)
			assert.Equal(t, u.Name, find.Name)
		},
	},
}

var indexCases = []test.SyncUnitCase{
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
			userName := fmt.Sprintf("Watch-%d", time.Now().UnixNano())
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}

			indexes := c.Collection(u.TableName()).Indexes()
			indexName, err := indexes.CreateOne(ctx, mongo.IndexModel{
				Keys: bson.M{
					"name": 1,
				},
			})
			assert.NoError(t, err)
			defer func() {
				_, err = indexes.DropOne(ctx, indexName)
				assert.NoError(t, err)
			}()

			cur, err := indexes.List(ctx)
			assert.NoError(t, err)
			defer cur.Close(ctx)
			raws := make([]map[string]interface{}, 0)
			err = cur.All(ctx, &raws)
			assert.NoError(t, err)
			assert.Equal(t, 2, len(raws))
			assert.Equal(t, indexName, raws[1]["name"])
		},
	},
}

var dropCases = []test.SyncUnitCase{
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
			userName := fmt.Sprintf("Drop-%d", time.Now().UnixNano())
			collectionName := "user_clone"
			u := &unitUser{
				ID:            primitive.NewObjectID(),
				CreatedAt:     &now,
				UpdatedAt:     &now,
				DeletedAt:     &now,
				Name:          userName,
				FollowerTotal: 10,
				Description:   null.StringFrom("some test"),
			}
			res, err := c.Collection(collectionName).
				InsertOne(ctx, u)
			assert.NoError(t, err)
			assert.Equal(t, u.ID, res.InsertedID)

			find := new(unitUser)
			err = c.Collection(collectionName).
				FindOne(ctx, bson.M{
					"_id": u.ID,
				}).
				Decode(find)
			assert.NoError(t, err)
			assert.Equal(t, u.FollowerTotal, find.FollowerTotal)
			assert.Equal(t, u.Name, find.Name)

			err = c.Collection(collectionName).
				Drop(ctx)
			assert.NoError(t, err)

			find = new(unitUser)
			err = c.Collection(collectionName).
				FindOne(ctx, bson.M{
					"_id": u.ID,
				}).
				Decode(find)
			assert.Error(t, err)
			assert.Equal(t, mongo.ErrNoDocuments.Error(), err.Error())
		},
	},
}

func TestCollection(t *testing.T) {
	t.Run("Collection-Method", func(t *testing.T) {
		test.RunSyncCases(t, collectionMethodCases...)
	})

	t.Run("Aggregate", func(t *testing.T) {
		test.RunSyncCases(t, aggregateCases...)
	})

	t.Run("Find", func(t *testing.T) {
		test.RunSyncCases(t, findCases...)
	})

	t.Run("Watch", func(t *testing.T) {
		test.RunSyncCases(t, watchCases...)
	})

	t.Run("Indexes", func(t *testing.T) {
		test.RunSyncCases(t, indexCases...)
	})

	t.Run("Drop", func(t *testing.T) {
		test.RunSyncCases(t, dropCases...)
	})
}
