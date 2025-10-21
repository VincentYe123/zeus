package redis

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"gitlab.qomolo.com/changqing.ye/zeus/internal"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

func TestConn_GetOriginConnect(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := NewRedis(&globalConfig)
		assert.NotNil(t, client)
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		err := client.Ping(context.Background()).Err()
		assert.NoError(t, err)
	})
}

func TestConn_Do(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := NewRedis(&globalConfig)
		assert.NotNil(t, client)
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "redis normal")

		key := fmt.Sprintf("ut.%d", time.Now().Unix())
		value := time.Now().String()

		rp, err := client.Do(ctx, "set", key, value).Result()
		assert.NoError(t, err)
		assert.Equal(t, "OK", rp)

		defer func() {
			_, e := client.Do(ctx, "del", key).Result()
			if e != nil {
				err = e
			}
		}()

		v, err := client.Do(ctx, "get", key).Result()
		assert.NoError(t, err)

		assert.Equal(t, value, v)
	})
}

func TestConn_Flush(t *testing.T) {
	t.Run("pipeline", func(t *testing.T) {
		client := NewRedis(&globalConfig)
		assert.NotNil(t, client)
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "redis normal")

		key := fmt.Sprintf("ut.%d", time.Now().Unix())
		m := map[string]interface{}{
			"1": time.Now().UnixNano(),
			"2": time.Now().UnixNano(),
		}

		pipe := client.Pipeline()
		for field, value := range m {
			_ = pipe.HSet(ctx, key, field, value)
		}

		cmds, e := pipe.Exec(ctx)
		assert.NoError(t, e)

		for _, cmd := range cmds {
			rp := cmd.(*redis.IntCmd).Val()
			assert.Equal(t, int64(1), rp)
		}

		v, e := client.HGet(ctx, key, "1").Result()
		assert.NoError(t, e)
		assert.Equal(t, strconv.Itoa(int(m["1"].(int64))), v)
	})
}

func TestConn_PubSub(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := NewRedis(&globalConfig)
		assert.NotNil(t, client)
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()
		tracer := tracing.GetGlobalTracer()
		if tracer == nil || tracer.Tracer == nil {
			tracing.New(&globalTraceConfig)
			defer tracing.Close()
		}
		ctx := internal.WrapperContextWithTracerSpan(context.Background(), tracing.GetGlobalTracer(), "redis normal")

		channelName := "test_channel"

		done := make(chan interface{}, 1)
		cancelCtx, cancel := context.WithCancel(ctx)
		pubsub := client.Subscribe(cancelCtx, channelName)
		defer func(pubsub *redis.PubSub) {
			_ = pubsub.Close()
		}(pubsub)

		go func() {
			done <- nil

			msg, err := pubsub.ReceiveMessage(ctx)
			assert.Nil(t, err)

			done <- msg.Payload
		}()

		<-done
		sendMsg := "msg"
		err := client.Publish(ctx, channelName, sendMsg).Err()
		assert.Nil(t, err)

		receiveMsg := <-done
		assert.Equal(t, sendMsg, receiveMsg)

		cancel()
	})
}
