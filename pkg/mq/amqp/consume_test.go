package amqp

import (
	"context"
	"os"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"

	toxiproxy "github.com/Shopify/toxiproxy/client"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"
)

var testSessionSingleConsumeStream = []test.SyncUnitCase{
	{
		Name: "normal",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)

			var beforeCount int
			err = s.ChannelDo(func(ch *amqp.Channel) error {
				bq, e := ch.QueueInspect(s.GetConfig().QueueName)
				if e != nil {
					return e
				}
				beforeCount = bq.Messages
				return nil
			})
			assert.NoError(t, err)

			data := time.Now().Format(time.RFC3339Nano)
			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(data),
			}, PushOption{})
			assert.NoError(t, err)

			isConsume := make(chan bool)
			go func() {
				_ = s.SingleConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
					b := string(d.Body)
					if b == data {
						isConsume <- true
					}
					return nil
				}, ConsumeOption{})
			}()

			select {
			case res := <-isConsume:
				assert.Equal(t, true, res)
				err = s.Close()
				assert.NoError(t, err)

				after := inspectQueueByNewSession(t, q, "unit")
				if beforeCount != 0 {
					assert.Less(t, after.Messages, beforeCount)
				}
			case tm := <-time.Tick(time.Second * 15):
				assert.NotNil(t, tm)
			}
		},
	},
	{
		Name: "disconnect",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)
			defer s.Close()

			// 断网
			_ = toxiProxy.Disable()
			time.Sleep(time.Second)
			defer func() {
				_ = toxiProxy.Enable()
				time.Sleep(time.Second)
			}()

			err = s.SingleConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
				return nil
			}, ConsumeOption{})
			assert.EqualError(t, err, ErrNotConnected.Error())
		},
	},
	{
		Name: "invalid exchange",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			globalConfig.Session["SessionSingleConsumeStream"] = &SessionConfig{
				QueueName:    "SessionSingleConsumeStream",
				ExchangeName: "invalid",
				RoutingKey:   "",
				Durable:      true,
			}
			q := New(&globalConfig)
			s, err := q.NewSession("SessionSingleConsumeStream")
			assert.NoError(t, err)
			defer s.Close()

			err = s.SingleConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
				return nil
			}, ConsumeOption{})
			assert.Error(t, err)
		},
	},
	{
		Name: "sudden close",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)

			// 增加延迟
			tc, err := toxiProxy.AddToxic("invalid queue",
				"latency", "",
				1, toxiproxy.Attributes{
					"latency": 2000,
				})
			assert.NoError(t, err)
			defer func() {
				_ = toxiProxy.RemoveToxic(tc.Name)
			}()
			go func() {
				time.Sleep(time.Second)
				err = s.Close()
				assert.NoError(t, err)
			}()

			err = s.SingleConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
				return nil
			}, ConsumeOption{})
			assert.NotNil(t, err)
			assert.NotEqual(t, err, ErrNotConnected)
		},
	},
	{
		Name: "reconnect after init consumer",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)

			var beforeCount int
			err = s.ChannelDo(func(ch *amqp.Channel) error {
				bq, e := ch.QueueInspect(s.GetConfig().QueueName)
				if e != nil {
					return e
				}
				beforeCount = bq.Messages
				return nil
			})
			assert.NoError(t, err)

			data := time.Now().Format(time.RFC3339Nano)

			isConsume := make(chan bool)
			go func() {
				_ = s.SingleConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
					b := string(d.Body)
					if b == data {
						isConsume <- true
					}
					return nil
				}, ConsumeOption{})
			}()
			// 创建消费者后等待消费者连接成功
			time.Sleep(time.Second * 3)

			// 断网
			_ = toxiProxy.Disable()
			time.Sleep(time.Second)

			// 恢复
			_ = toxiProxy.Enable()
			time.Sleep(time.Second * 10)

			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(data),
			}, PushOption{})
			assert.NoError(t, err)

			select {
			case res := <-isConsume:
				assert.Equal(t, true, res)
				err = s.Close()
				assert.NoError(t, err)

				after := inspectQueueByNewSession(t, q, "unit")
				if beforeCount != 0 {
					assert.Less(t, after.Messages, beforeCount)
				}
			case tm := <-time.Tick(time.Second * 15):
				assert.Nil(t, tm)
			}
		},
	},
	{
		Name: "reconnect before init consumer",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)
			defer s.Close()

			data := time.Now().Format(time.RFC3339Nano)

			wg := new(sync.WaitGroup)
			wg.Add(1)
			go func() {
				defer wg.Done()
				err = s.SingleConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
					return nil
				}, ConsumeOption{})
				assert.Error(t, err)
			}()

			// 创建消费者后，直接断网
			// 不等待消费者连接成功
			_ = toxiProxy.Disable()
			time.Sleep(time.Second)

			// 恢复
			_ = toxiProxy.Enable()
			time.Sleep(time.Second * 10)

			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(data),
			}, PushOption{})
			assert.NoError(t, err)

			wg.Wait()
		},
	},
	{
		Name: "long consumer tag",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)
			defer s.Close()

			baseInfix := os.Args[0]
			for i := 0; i < 128; i++ {
				baseInfix += strconv.Itoa(i)
			}
			os.Args[0] = baseInfix

			data := time.Now().Format(time.RFC3339Nano)
			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(data),
			}, PushOption{})
			assert.NoError(t, err)

			isConsume := make(chan bool)
			go func() {
				_ = s.SingleConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
					b := string(d.Body)
					if b == data {
						isConsume <- true
					}
					return nil
				}, ConsumeOption{})
			}()

			select {
			case res := <-isConsume:
				assert.Equal(t, true, res)
			case tm := <-time.Tick(time.Second * 15):
				assert.Nil(t, tm)
			}
		},
	},
	{
		Name: "passive-exist",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			globalConfig.Session["SingleConsumeStreamPassiveExist"] = &SessionConfig{
				QueueName:    "unittest",
				ExchangeName: "boot",
				RoutingKey:   "",
				Durable:      true,
				Passive:      true,
			}
			q := New(&globalConfig)
			s, err := q.NewSession("SingleConsumeStreamPassiveExist")
			assert.NoError(t, err)

			var beforeCount int
			err = s.ChannelDo(func(ch *amqp.Channel) error {
				bq, e := ch.QueueInspect(s.GetConfig().QueueName)
				if e != nil {
					return e
				}
				beforeCount = bq.Messages
				return nil
			})
			assert.NoError(t, err)

			data := time.Now().Format(time.RFC3339Nano)
			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(data),
			}, PushOption{})
			assert.NoError(t, err)

			isConsume := make(chan bool)
			go func() {
				_ = s.SingleConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
					b := string(d.Body)
					if b == data {
						isConsume <- true
					}
					return nil
				}, ConsumeOption{})
			}()

			select {
			case res := <-isConsume:
				assert.Equal(t, true, res)
				err = s.Close()
				assert.NoError(t, err)

				after := inspectQueueByNewSession(t, q, "SingleConsumeStreamPassiveExist")
				if beforeCount != 0 {
					assert.Less(t, after.Messages, beforeCount)
				}
			case tm := <-time.Tick(time.Second * 15):
				assert.Nil(t, tm)
			}
		},
	},
	{
		Name: "passive-not-exist",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			globalConfig.Session["SingleConsumeStreamPassiveNotExist"] = &SessionConfig{
				QueueName:    "SingleConsumeStreamPassiveNotExist",
				ExchangeName: "",
				RoutingKey:   "SingleConsumeStreamPassiveNotExist",
				Durable:      true,
				Passive:      true,
			}
			q := New(&globalConfig)
			_, err := q.NewSession("SingleConsumeStreamPassiveNotExist")
			assert.Error(t, err)
			assert.Equal(t, ErrNotConnected, err)
		},
	},
	{
		Name: "reconnect when consumer hang",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)

			normalData := time.Now().Format(time.RFC3339Nano)
			reconnectData := time.Now().Add(time.Hour).Format(time.RFC3339Nano)
			isDisconnect := make(chan bool)
			isReconnect := make(chan bool)

			go func() {
				_ = s.SingleConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
					data := string(d.Body)
					if data == normalData {
						// 等待断连
						<-isDisconnect
						// 模拟内部hang住
						time.Sleep(time.Hour)
					} else if data == reconnectData {
						// 重连成功
						isReconnect <- true
					}
					return nil
				}, ConsumeOption{})
			}()
			// 创建消费者后等待消费者连接成功
			time.Sleep(time.Second * 3)

			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(normalData),
			}, PushOption{})
			assert.NoError(t, err)

			// 断连
			_ = toxiProxy.Disable()
			isDisconnect <- true

			// 发送消息失败
			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(normalData),
			}, PushOption{})
			assert.Error(t, err)
			// assert.Equal(t, amqp.ErrClosed, err)
			// assert.Equal(t, ErrNotConnected, err)

			// 持续断连
			time.Sleep(time.Second * 15)

			// 恢复
			_ = toxiProxy.Enable()
			// 等待消费者连接成功
			time.Sleep(time.Second * 10)

			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(reconnectData),
			}, PushOption{})
			assert.NoError(t, err)

			select {
			case res := <-isReconnect:
				assert.Equal(t, true, res)
				err = s.Close()
				assert.NoError(t, err)
			case tm := <-time.Tick(time.Second * 15):
				assert.Nil(t, tm)
			}
		},
	},
}

var testSessionNoAutoAckConsumeStream = []test.SyncUnitCase{
	{
		Name: "invalid mode",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)

			err = s.NoAutoAckConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
				return nil
			}, ConsumeOption{
				AutoAck: true,
			})
			assert.Error(t, err)
		},
	},
	{
		Name: "ack",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)

			var beforeCount int
			err = s.ChannelDo(func(ch *amqp.Channel) error {
				bq, e := ch.QueueInspect(s.GetConfig().QueueName)
				if e != nil {
					return e
				}
				beforeCount = bq.Messages
				return nil
			})
			assert.NoError(t, err)

			data := time.Now().Format(time.RFC3339Nano)
			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(data),
			}, PushOption{})
			assert.NoError(t, err)

			isConsume := make(chan bool)
			go func() {
				_ = s.NoAutoAckConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
					b := string(d.Body)
					if b == data {
						e := d.Ack(false)
						assert.NoError(t, e)
						isConsume <- true
					}
					return nil
				}, ConsumeOption{})
			}()

			select {
			case res := <-isConsume:
				assert.Equal(t, true, res)
				err = s.Close()
				assert.NoError(t, err)

				after := inspectQueueByNewSession(t, q, "unit")
				assert.Equal(t, after.Messages, beforeCount)
			case tm := <-time.Tick(time.Second * 15):
				assert.Nil(t, tm)
			}
		},
	},
	{
		Name: "reject",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)

			var beforeCount int
			err = s.ChannelDo(func(ch *amqp.Channel) error {
				bq, e := ch.QueueInspect(s.GetConfig().QueueName)
				if e != nil {
					return e
				}
				beforeCount = bq.Messages
				return nil
			})
			assert.NoError(t, err)

			data := time.Now().Format(time.RFC3339Nano)
			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(data),
			}, PushOption{})
			assert.NoError(t, err)

			isConsume := make(chan bool)
			go func() {
				_ = s.NoAutoAckConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
					b := string(d.Body)
					if b == data {
						e := d.Reject(true)
						assert.NoError(t, e)
						isConsume <- true
					}
					return nil
				}, ConsumeOption{})
			}()

			select {
			case res := <-isConsume:
				assert.Equal(t, true, res)
				err = s.Close()
				assert.NoError(t, err)

				after := inspectQueueByNewSession(t, q, "unit")
				assert.Greater(t, after.Messages, beforeCount)
			case tm := <-time.Tick(time.Second * 15):
				assert.Nil(t, tm)
			}
		},
	},
	{
		Name: "un ack",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)

			var beforeCount int
			err = s.ChannelDo(func(ch *amqp.Channel) error {
				bq, e := ch.QueueInspect(s.GetConfig().QueueName)
				if e != nil {
					return e
				}
				beforeCount = bq.Messages
				return nil
			})
			assert.NoError(t, err)

			data := time.Now().Format(time.RFC3339Nano)
			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(data),
			}, PushOption{})
			assert.NoError(t, err)

			isConsume := make(chan bool)
			go func() {
				_ = s.NoAutoAckConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
					b := string(d.Body)
					if b == data {
						isConsume <- true
					}
					return nil
				}, ConsumeOption{})
			}()

			select {
			case res := <-isConsume:
				assert.Equal(t, true, res)
				err = s.Close()
				assert.NoError(t, err)

				after := inspectQueueByNewSession(t, q, "unit")
				assert.Greater(t, after.Messages, beforeCount)
			case tm := <-time.Tick(time.Second * 15):
				assert.Nil(t, tm)
			}
		},
	},
	{
		Name: "consume error",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)

			data := time.Now().Format(time.RFC3339Nano)
			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(data),
			}, PushOption{})
			assert.NoError(t, err)

			err = s.NoAutoAckConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
				err = s.Close()
				assert.NoError(t, err)

				err = d.Ack(false)
				return err
			}, ConsumeOption{})
			assert.Error(t, err)
		},
	},
}

var testSessionStream = []test.SyncUnitCase{
	{
		Name: "normal",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			q := New(&globalConfig)
			s, err := q.NewSession("unit")
			assert.NoError(t, err)

			var beforeCount int
			err = s.ChannelDo(func(ch *amqp.Channel) error {
				sessionConfig := s.GetConfig()
				bq, e := ch.QueueInspect(sessionConfig.QueueName)
				if e != nil {
					return e
				}
				beforeCount = bq.Messages

				e = ch.QueueBind(
					sessionConfig.QueueName,
					sessionConfig.RoutingKey,
					sessionConfig.ExchangeName,
					false,
					nil,
				)
				if e != nil {
					return e
				}

				e = ch.Qos(1, 0, false)
				if e != nil {
					return e
				}
				return nil
			})
			assert.NoError(t, err)

			data := time.Now().Format(time.RFC3339Nano)
			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(data),
			}, PushOption{})
			assert.NoError(t, err)

			isConsume := make(chan bool)
			go func() {
				_ = s.Stream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
					b := string(d.Body)
					if b == data {
						isConsume <- true
					}
					return nil
				}, ConsumeOption{
					AutoAck: true,
				})
			}()

			select {
			case res := <-isConsume:
				assert.Equal(t, true, res)
				err = s.Close()
				assert.NoError(t, err)

				after := inspectQueueByNewSession(t, q, "unit")
				if beforeCount != 0 {
					assert.Less(t, after.Messages, beforeCount)
				}
			case tm := <-time.Tick(time.Second * 15):
				assert.Nil(t, tm)
			}
		},
	},
	{
		Name: "no-exchange",
		Func: func(t *testing.T) {
			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}
			globalConfig.Session["StreamNoExchange"] = &SessionConfig{
				QueueName:    "StreamNoExchange",
				ExchangeName: "",
				RoutingKey:   "StreamNoExchange",
				Durable:      true,
			}
			q := New(&globalConfig)
			s, err := q.NewSession("StreamNoExchange")
			assert.NoError(t, err)

			var beforeCount int
			err = s.ChannelDo(func(ch *amqp.Channel) error {
				sessionConfig := s.GetConfig()
				bq, e := ch.QueueInspect(sessionConfig.QueueName)
				if e != nil {
					return e
				}
				beforeCount = bq.Messages
				return nil
			})
			assert.NoError(t, err)

			data := time.Now().Format(time.RFC3339Nano)
			err = s.Push(context.Background(), &amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(data),
			}, PushOption{})
			assert.NoError(t, err)

			isConsume := make(chan bool)
			go func() {
				_ = s.Stream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
					b := string(d.Body)
					if b == data {
						isConsume <- true
					}
					return nil
				}, ConsumeOption{
					AutoAck: true,
				})
			}()

			select {
			case res := <-isConsume:
				assert.Equal(t, true, res)
				err = s.Close()
				assert.NoError(t, err)

				after := inspectQueueByNewSession(t, q, "StreamNoExchange")
				if beforeCount != 0 {
					assert.Less(t, after.Messages, beforeCount)
				}
			case tm := <-time.Tick(time.Second * 15):
				assert.Nil(t, tm)
			}
		},
	},
}

var benchmarkSessionSingleConsumeStream = []test.SyncBenchmarkUnitCase{
	{
		Name: "memory leak",
		Func: func(b *testing.B) {
			test.RunPProfInBackground("")

			globalConfig.Session["MemoryLeakTest"] = &SessionConfig{
				QueueName:    "MemoryLeakTest",
				ExchangeName: "MemoryLeakTest",
				RoutingKey:   "",
				Durable:      true,
				AutoDelete:   false,
				Exclusive:    false,
				NoWait:       false,
			}
			q := New(&Config{
				Endpoint:       globalConfig.Endpoint,
				UserName:       globalConfig.UserName,
				Password:       globalConfig.Password,
				VHost:          globalConfig.VHost,
				ConnectTimeout: globalConfig.ConnectTimeout,
				ReconnectDelay: globalConfig.ReconnectDelay,
				ReInitDelay:    globalConfig.ReInitDelay,
				Session:        globalConfig.Session,
				Config: &render.Config{
					Stdout: false,
				},
			})
			s, err := q.NewSession("MemoryLeakTest")
			assert.NoError(b, err)
			defer s.Close()

			// 记录之前内存状况
			runtime.GC()
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			before := m.HeapInuse

			allCount := 10000
			curCount := 0
			consumeSuccess := make(chan bool)
			go func() {
				_ = s.SingleConsumeStream(context.Background(), func(ctx context.Context, d amqp.Delivery) error {
					curCount++
					if curCount == allCount {
						consumeSuccess <- true
					}
					return nil
				}, ConsumeOption{})
			}()
			// 等待消费者初始化完毕
			time.Sleep(time.Second * 5)

			data := time.Now().Format(time.RFC3339Nano)
			for i := 0; i < 10; i++ {
				go func() {
					for j := 0; j < allCount/10; j++ {
						err = s.Push(context.Background(), &amqp.Publishing{
							ContentType: "text/plain",
							Body:        []byte(data),
						}, PushOption{})
						assert.NoError(b, err)
					}
				}()
			}

			<-consumeSuccess

			// 记录之后内存状况
			runtime.GC()
			runtime.ReadMemStats(&m)
			// 应小于 1024 KB
			assert.LessOrEqual(b, (m.HeapInuse-before)>>10, uint64(1024))
		},
	},
}

func TestMSGConsume(t *testing.T) {
	t.Run("Session_SingleConsumeStream", func(t *testing.T) {
		test.RunSyncCases(t, testSessionSingleConsumeStream...)
	})

	t.Run("Session_NoAutoAckConsumeStream", func(t *testing.T) {
		test.RunSyncCases(t, testSessionNoAutoAckConsumeStream...)
	})

	t.Run("Session_Stream", func(t *testing.T) {
		test.RunSyncCases(t, testSessionStream...)
	})
}

func BenchmarkNew(b *testing.B) {
	b.Run("Session_SingleConsumeStream", func(b *testing.B) {
		test.RunSyncBenchmarkCases(b, benchmarkSessionSingleConsumeStream...)
	})
}

// 通过新建session检查当前队列
// 为避免旧session中拒绝消息，需新建session获取
func inspectQueueByNewSession(t assert.TestingT, q *Queue, name string) amqp.Queue {
	ns, err := q.NewSession(name)
	assert.NoError(t, err)
	assert.NotNil(t, ns)
	assert.Equal(t, true, ns.IsReady())
	defer ns.Close()

	var aq amqp.Queue
	err = ns.ChannelDo(func(ch *amqp.Channel) error {
		aq, err = ch.QueueInspect(ns.GetConfig().QueueName)
		if err != nil {
			return err
		}
		return nil
	})
	assert.NoError(t, err)

	return aq
}
