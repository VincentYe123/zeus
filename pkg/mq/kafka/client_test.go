package kafka

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"

	"github.com/IBM/sarama"
	toxiproxy "github.com/Shopify/toxiproxy/client"
	"github.com/stretchr/testify/assert"
)

var (
	globalConfig      Config
	toxiProxy         *toxiproxy.Proxy
	globalTraceConfig tracing.Config
)

func TestMain(m *testing.M) {
	var unitConfig *test.UnitConfig
	toxiProxy, unitConfig = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"kafka",
	)

	globalConfig = Config{
		Endpoints: []*EndpointConfig{
			{
				Address: unitConfig.Kafka.Address,
				Port:    unitConfig.Kafka.Port,
			},
		},
		AppID:             "z-boot",
		ChannelBufferSize: 128,
		Version:           "2.3.0",
		Consumer: &ConsumerConfig{
			MaxProcessingTime: ctime.Duration(time.Millisecond * 500),
			ReturnError:       true,
		},
		Producer: &ProducerConfig{
			ReturnSuccess:      true,
			ReturnError:        true,
			RequiredAckTimeout: ctime.Duration(time.Second * 5),
			RequiredAckType:    RequiredAckTypeWaitForAll,
		},
		Config: &render.Config{
			Stdout: true,
		},
	}

	// 链路追踪单测
	globalTraceConfig = tracing.Config{
		AppName: "z-boot-test",
		Sampler: &tracing.SamplerConfig{
			Param: 1,
		},
		Reporter: &tracing.ReporterConfig{
			CollectorEndpoint: unitConfig.Trace.CollectorEndpoint,
		},
		Config: &render.Config{
			Stdout: true,
		},
		Span: &tracing.SpanConfig{Verbose: true},
	}

	code := m.Run()

	test.CloseUnitProxy()

	os.Exit(code)
}

func TestNewClient(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := newProxyClient(&globalConfig)
		defer client.Close()
	})

	t.Run("invalid config", func(t *testing.T) {
		assert.Panics(t, func() {
			newProxyClient(nil)
		})

		assert.Panics(t, func() {
			newProxyClient(&Config{})
		})

		assert.Panics(t, func() {
			newProxyClient(&Config{
				Endpoints: []*EndpointConfig{
					{
						Address: "localhost",
						Port:    9999,
					},
				},
				AppID:    globalConfig.AppID,
				Version:  globalConfig.Version,
				Consumer: globalConfig.Consumer,
				Producer: globalConfig.Producer,
			})
		})

		assert.Panics(t, func() {
			newProxyClient(&Config{
				Endpoints: globalConfig.Endpoints,
				Version:   "abc",
			})
		})

		assert.Panics(t, func() {
			newProxyClient(&Config{
				Endpoints: globalConfig.Endpoints,
				AppID:     globalConfig.AppID,
				Version:   globalConfig.Version,
				Consumer:  globalConfig.Consumer,
				Producer: &ProducerConfig{
					RequiredAckType: "something",
					ReturnSuccess:   true,
					ReturnError:     true,
				},
			})
		})

		assert.Panics(t, func() {
			newProxyClient(&Config{
				Endpoints: globalConfig.Endpoints,
				AppID:     globalConfig.AppID,
				Version:   globalConfig.Version,
				Consumer:  globalConfig.Consumer,
				Producer: &ProducerConfig{
					PartitionStrategy: "something",
					ReturnSuccess:     true,
					ReturnError:       true,
				},
			})
		})

		assert.Panics(t, func() {
			newProxyClient(&Config{
				Endpoints: globalConfig.Endpoints,
				AppID:     globalConfig.AppID,
				Version:   globalConfig.Version,
				Consumer: &ConsumerConfig{
					BalanceStrategy: "something",
				},
				Producer: globalConfig.Producer,
			})
		})
	})

	t.Run("default config", func(t *testing.T) {
		c := newProxyClient(&Config{
			Endpoints: globalConfig.Endpoints,
		})
		defer c.Close()

		conf := c.config
		assert.NotNil(t, conf.Config)
		assert.Equal(t, _infoFile, conf.Config.OutFile)
		assert.Equal(t, defaultPattern, conf.Config.StdoutPattern)
		assert.Equal(t, defaultPattern, conf.Config.OutPattern)
		assert.NotNil(t, c.GetFullConfig())
	})

	t.Run("NewAsyncProducer", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			client := newProxyClient(&globalConfig)
			defer client.Close()

			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}

			producer, err := client.NewAsyncProducer()
			assert.NoError(t, err)
			defer producer.Close()

			wg := new(sync.WaitGroup)
			wg.Add(1)
			isSuccess := false
			topic := "TestClient_NewAsyncProducer-normal"
			key := strconv.FormatInt(time.Now().UnixNano(), 10)
			value := time.Now().String()
			go func() {
				defer wg.Done()
				select {
				case resp := <-producer.Successes():
					isSuccess = true

					assert.NotNil(t, resp)
					assert.Equal(t, topic, resp.Topic)
					keyBytes, err := resp.Key.Encode()
					assert.NoError(t, err)
					assert.Equal(t, key, string(keyBytes))
					valueBytes, err := resp.Value.Encode()
					assert.NoError(t, err)
					assert.Equal(t, value, string(valueBytes))
				case resp := <-producer.Errors():
					isSuccess = false
					assert.Nil(t, resp)
				}
			}()

			message := &sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			}
			producer.Input() <- message

			wg.Wait()
			assert.True(t, isSuccess)
		})

		t.Run("disconnect", func(t *testing.T) {
			client := newProxyClient(&globalConfig)
			defer client.Close()

			producer, err := client.NewAsyncProducer()
			assert.NoError(t, err)
			defer producer.Close()

			// 断网
			_ = toxiProxy.Disable()
			time.Sleep(time.Second)
			defer func() {
				_ = toxiProxy.Enable()
				time.Sleep(time.Second)
			}()

			wg := new(sync.WaitGroup)
			wg.Add(1)
			isFail := false
			topic := "TestClient_NewAsyncProducer-disconnect"
			key := strconv.FormatInt(time.Now().UnixNano(), 10)
			value := time.Now().String()
			go func() {
				defer wg.Done()
				select {
				case resp := <-producer.Successes():
					isFail = false
					assert.Nil(t, resp)
				case resp := <-producer.Errors():
					isFail = true
					assert.NotNil(t, resp)
					assert.True(t, strings.Contains(resp.Error(), sarama.ErrOutOfBrokers.Error()))
				}
			}()

			message := &sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			}
			producer.Input() <- message

			wg.Wait()
			assert.True(t, isFail)
		})

		t.Run("reconnect", func(t *testing.T) {
			client := newProxyClient(&globalConfig)
			defer client.Close()

			topic := "TestClient_NewAsyncProducer-reconnect"
			key := strconv.FormatInt(time.Now().UnixNano(), 10)
			value := time.Now().String()

			producer, err := client.NewAsyncProducer()
			assert.NoError(t, err)
			defer producer.Close()

			// 断网
			_ = toxiProxy.Disable()
			time.Sleep(time.Second)

			wg := new(sync.WaitGroup)
			wg.Add(1)
			offset := 0
			go func() {
				defer wg.Done()
				for {
					if offset == 2 {
						break
					}
					select {
					case resp := <-producer.Successes():
						if offset == 0 {
							assert.Nil(t, resp)
						} else if offset == 1 {
							assert.NotNil(t, resp)
							assert.Equal(t, topic, resp.Topic)
							keyBytes, err := resp.Key.Encode()
							assert.NoError(t, err)
							assert.Equal(t, key, string(keyBytes))
							valueBytes, err := resp.Value.Encode()
							assert.NoError(t, err)
							assert.Equal(t, value, string(valueBytes))
						}
					case resp := <-producer.Errors():
						if offset == 0 {
							assert.NotNil(t, resp)
							assert.True(t, strings.Contains(resp.Error(), sarama.ErrOutOfBrokers.Error()))
						} else if offset == 1 {
							assert.Nil(t, resp)
						}
					}
					offset++
				}
			}()

			message := &sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			}
			producer.Input() <- message
			time.Sleep(time.Second * 5)

			_ = toxiProxy.Enable()
			time.Sleep(time.Second)

			producer.Input() <- message

			wg.Wait()
		})
	})

	t.Run("NewSyncProducer", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			client := newProxyClient(&globalConfig)
			defer client.Close()

			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}

			topic := "TestClient_NewSyncProducer-normal"
			key := strconv.FormatInt(time.Now().UnixNano(), 10)
			value := time.Now().String()

			producer, err := client.NewSyncProducer()
			assert.NoError(t, err)
			defer producer.Close()

			_, _, err = producer.SendMessage(&sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			})
			assert.NoError(t, err)
		})

		t.Run("disconnect", func(t *testing.T) {
			client := newProxyClient(&globalConfig)
			defer client.Close()

			topic := "TestClient_NewSyncProducer-disconnect"
			key := strconv.FormatInt(time.Now().UnixNano(), 10)
			value := time.Now().String()

			producer, err := client.NewSyncProducer()
			assert.NoError(t, err)
			defer producer.Close()

			// 断网
			_ = toxiProxy.Disable()
			time.Sleep(time.Second)
			defer func() {
				_ = toxiProxy.Enable()
				time.Sleep(time.Second)
			}()

			_, _, err = producer.SendMessage(&sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			})
			assert.Error(t, err)
			assert.True(t, strings.Contains(err.Error(), sarama.ErrOutOfBrokers.Error()))
		})

		t.Run("reconnect", func(t *testing.T) {
			client := newProxyClient(&globalConfig)
			defer client.Close()

			topic := "TestClient_NewSyncProducer-reconnect"
			key := strconv.FormatInt(time.Now().UnixNano(), 10)
			value := time.Now().String()

			producer, err := client.NewSyncProducer()
			assert.NoError(t, err)
			defer producer.Close()

			// 断网
			_ = toxiProxy.Disable()
			time.Sleep(time.Second)

			msg := &sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			}
			_, _, err = producer.SendMessage(msg)
			assert.Error(t, err)
			assert.True(t, strings.Contains(err.Error(), sarama.ErrOutOfBrokers.Error()))
			time.Sleep(time.Second)

			_ = toxiProxy.Enable()
			time.Sleep(time.Second)

			_, _, err = producer.SendMessage(&sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			})
			assert.NoError(t, err)
		})
	})

	t.Run("NewConsumer", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			client := newProxyClient(&globalConfig)
			defer client.Close()

			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}

			topic := "TestClient_NewConsumer-normal"
			key := strconv.FormatInt(time.Now().UnixNano(), 10)
			value := time.Now().String()
			partition, offset, err := prepareMessage(client, &sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			})
			assert.NoError(t, err)

			consumer, err := client.NewConsumer()
			assert.NoError(t, err)
			defer consumer.Close()

			partitionConsumer, err := consumer.ConsumePartition(topic, partition, offset)
			assert.NoError(t, err)
			defer partitionConsumer.Close()

			isConsume := false
			select {
			case resp := <-partitionConsumer.Messages():
				isConsume = true
				assert.Equal(t, topic, resp.Topic)
				assert.Equal(t, key, string(resp.Key))
				assert.Equal(t, value, string(resp.Value))
			case resp := <-partitionConsumer.Errors():
				assert.Nil(t, resp)
			}
			assert.True(t, isConsume)
		})

		t.Run("disconnect", func(t *testing.T) {
			client := newProxyClient(&globalConfig)
			defer client.Close()

			topic := "TestClient_NewConsumer-disconnect"
			key := strconv.FormatInt(time.Now().UnixNano(), 10)
			value := time.Now().String()
			partition, offset, err := prepareMessage(client, &sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			})
			assert.NoError(t, err)

			consumer, err := client.NewConsumer()
			assert.NoError(t, err)
			defer consumer.Close()

			partitionConsumer, err := consumer.ConsumePartition(topic, partition, offset)
			assert.NoError(t, err)
			defer partitionConsumer.Close()

			_ = toxiProxy.Disable()
			time.Sleep(10 * time.Second)
			defer func() {
				_ = toxiProxy.Enable()
				time.Sleep(time.Second)
			}()

			isConsume := true
			select {
			case resp := <-partitionConsumer.Messages():
				assert.Nil(t, resp)
			case resp := <-partitionConsumer.Errors():
				isConsume = false
				assert.NotNil(t, resp)
				assert.True(t, strings.Contains(resp.Error(), io.EOF.Error()))
			}
			assert.False(t, isConsume)
		})

		t.Run("reconnect", func(t *testing.T) {
			client := newProxyClient(&globalConfig)
			defer client.Close()

			topic := "TestClient_NewConsumer-reconnect"
			key := strconv.FormatInt(time.Now().UnixNano(), 10)
			value := time.Now().String()
			partition, offset, err := prepareMessage(client, &sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			})
			assert.NoError(t, err)

			consumer, err := client.NewConsumer()
			assert.NoError(t, err)
			defer consumer.Close()

			partitionConsumer, err := consumer.ConsumePartition(topic, partition, offset)
			assert.NoError(t, err)
			defer partitionConsumer.Close()

			_ = toxiProxy.Disable()
			time.Sleep(time.Second)

			isConsume := true
			select {
			case resp := <-partitionConsumer.Messages():
				assert.Nil(t, resp)
			case resp := <-partitionConsumer.Errors():
				isConsume = false
				assert.NotNil(t, resp)
				assert.True(t, strings.Contains(resp.Error(), io.EOF.Error()))
			}
			assert.False(t, isConsume)

			_ = toxiProxy.Enable()
			time.Sleep(time.Second)

			isConsume = false
			select {
			case resp := <-partitionConsumer.Messages():
				isConsume = true
				assert.Equal(t, topic, resp.Topic)
				assert.Equal(t, key, string(resp.Key))
				assert.Equal(t, value, string(resp.Value))
				assert.Equal(t, offset, resp.Offset)
				assert.Equal(t, partition, resp.Partition)
			case resp := <-partitionConsumer.Errors():
				assert.Nil(t, resp)
			}
			assert.True(t, isConsume)
		})
	})

	t.Run("NewConsumerGroup", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			client := newProxyClient(&globalConfig)
			defer client.Close()

			tracer := tracing.GetGlobalTracer()
			if tracer == nil || tracer.Tracer == nil {
				tracing.New(&globalTraceConfig)
				defer tracing.Close()
			}

			topic := "TestClient_NewConsumerGroup-normal"
			key := strconv.FormatInt(time.Now().UnixNano(), 10)
			value := time.Now().String()
			partition, offset, err := prepareMessage(client, &sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			})
			assert.NoError(t, err)

			group, err := client.NewConsumerGroup(topic)
			assert.NoError(t, err)
			defer group.Close()
			go func() {
				e := <-group.Errors()
				assert.Nil(t, e)
			}()

			handler := &asyncConsumerGroupHandler{
				CleanupFunc: func(session sarama.ConsumerGroupSession) error {
					return nil
				},
				SetupFunc: func(session sarama.ConsumerGroupSession) error {
					session.MarkOffset(topic, partition, offset, "")
					return nil
				},
				ConsumeFunc: func(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
					for msg := range claim.Messages() {
						assert.Equal(t, topic, msg.Topic)
						assert.Equal(t, key, string(msg.Key))
						assert.Equal(t, value, string(msg.Value))
						assert.Equal(t, offset, msg.Offset)
						assert.Equal(t, partition, msg.Partition)
						// 消费成功
						session.MarkMessage(msg, "")
						break
					}
					return nil
				},
			}

			wg := new(sync.WaitGroup)
			wg.Add(1)
			go func() {
				defer wg.Done()
				err = group.Consume(context.Background(), []string{topic}, handler)
				assert.NoError(t, err)
			}()
			wg.Wait()
		})

		t.Run("disconnect", func(t *testing.T) {
			client := newProxyClient(&globalConfig)
			defer client.Close()

			topic := "TestClient_NewConsumerGroup-disconnect"
			key := strconv.FormatInt(time.Now().UnixNano(), 10)
			value := time.Now().String()
			partition, offset, err := prepareMessage(client, &sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			})
			assert.NoError(t, err)

			group, err := client.NewConsumerGroup(topic)
			assert.NoError(t, err)
			defer group.Close()
			go func() {
				e := <-group.Errors()
				assert.Nil(t, e)
			}()

			_ = toxiProxy.Disable()
			time.Sleep(time.Second)
			defer func() {
				_ = toxiProxy.Enable()
				time.Sleep(time.Second)
			}()

			handler := &asyncConsumerGroupHandler{
				CleanupFunc: func(session sarama.ConsumerGroupSession) error {
					return nil
				},
				SetupFunc: func(session sarama.ConsumerGroupSession) error {
					session.ResetOffset(topic, partition, offset, "")
					return nil
				},
				ConsumeFunc: func(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
					msg := <-claim.Messages()
					assert.Nil(t, msg)
					return nil
				},
			}

			wg := new(sync.WaitGroup)
			wg.Add(1)
			go func() {
				defer wg.Done()
				err = group.Consume(context.Background(), []string{topic}, handler)
				assert.Error(t, err)
				assert.True(t, strings.Contains(err.Error(), sarama.ErrOutOfBrokers.Error()))
			}()
			wg.Wait()
		})

		t.Run("reconnect", func(t *testing.T) {
			client := newProxyClient(&globalConfig)
			defer client.Close()

			topic := "TestClient_NewConsumerGroup-reconnect"
			key := strconv.FormatInt(time.Now().UnixNano(), 10)
			value := time.Now().String()
			partition, offset, err := prepareMessage(client, &sarama.ProducerMessage{
				Topic: topic,
				Key:   sarama.StringEncoder(key),
				Value: sarama.StringEncoder(value),
			})
			assert.NoError(t, err)

			group, err := client.NewConsumerGroup(topic)
			assert.NoError(t, err)
			defer group.Close()
			go func() {
				e := <-group.Errors()
				assert.Nil(t, e)
			}()

			_ = toxiProxy.Disable()
			time.Sleep(time.Second)

			handler := &asyncConsumerGroupHandler{
				CleanupFunc: func(session sarama.ConsumerGroupSession) error {
					return nil
				},
				SetupFunc: func(session sarama.ConsumerGroupSession) error {
					session.MarkOffset(topic, partition, offset, "")
					return nil
				},
				ConsumeFunc: func(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
					for msg := range claim.Messages() {
						assert.Equal(t, topic, msg.Topic)
						assert.Equal(t, key, string(msg.Key))
						assert.Equal(t, value, string(msg.Value))
						assert.Equal(t, offset, msg.Offset)
						assert.Equal(t, partition, msg.Partition)
						// 消费成功
						session.MarkMessage(msg, "")
						break
					}
					return nil
				},
			}

			wg := new(sync.WaitGroup)
			wg.Add(1)
			index := 0
			go func() {
				defer wg.Done()
				for {
					err = group.Consume(context.Background(), []string{topic}, handler)
					if index == 0 {
						assert.Error(t, err)
						assert.True(t, strings.Contains(err.Error(), sarama.ErrOutOfBrokers.Error()))
					} else {
						assert.NoError(t, err)
						return
					}
				}
			}()

			time.Sleep(time.Second * 5)

			_ = toxiProxy.Enable()
			index++
			time.Sleep(time.Second)

			wg.Wait()
		})
	})
}

func TestNewNativeClient(t *testing.T) {
	t.Run("invalid config", func(t *testing.T) {
		assert.Panics(t, func() {
			NewNativeClient(nil, nil)
		})
	})
}

func TestClient_ResetFullConfig(t *testing.T) {
	t.Run("invalid config", func(t *testing.T) {
		client := newProxyClient(&globalConfig)
		defer client.Close()

		kafkaConfig := sarama.NewConfig()
		kafkaConfig.Net.DialTimeout = -1
		err := client.ResetFullConfig(kafkaConfig)
		assert.Error(t, err)
	})
}
