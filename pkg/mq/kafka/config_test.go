package kafka

import (
	"reflect"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"

	"github.com/IBM/sarama"
	"github.com/stretchr/testify/assert"
)

func TestGetFullConfigByDefault(t *testing.T) {
	t.Run("producer-RequiredAckType", func(t *testing.T) {
		c, err := GetFullConfigByDefault(&Config{
			Endpoints: globalConfig.Endpoints,
		})
		assert.NoError(t, err)
		assert.Equal(t, sarama.WaitForLocal, c.Producer.RequiredAcks)

		c, err = GetFullConfigByDefault(&Config{
			Endpoints: globalConfig.Endpoints,
			Producer: &ProducerConfig{
				RequiredAckTimeout: ctime.Duration(time.Second * 5),
				RequiredAckType:    RequiredAckTypeNoResponse,
			},
		})
		assert.NoError(t, err)
		assert.Equal(t, sarama.NoResponse, c.Producer.RequiredAcks)

		c, err = GetFullConfigByDefault(&Config{
			Endpoints: globalConfig.Endpoints,
			Producer: &ProducerConfig{
				RequiredAckType: RequiredAckTypeWaitForLocal,
			},
		})
		assert.NoError(t, err)
		assert.Equal(t, sarama.WaitForLocal, c.Producer.RequiredAcks)

		c, err = GetFullConfigByDefault(&Config{
			Endpoints: globalConfig.Endpoints,
			Producer: &ProducerConfig{
				RequiredAckType: RequiredAckTypeWaitForAll,
			},
		})
		assert.NoError(t, err)
		assert.Equal(t, sarama.WaitForAll, c.Producer.RequiredAcks)
	})

	t.Run("producer-PartitionStrategy", func(t *testing.T) {
		topic := "producer-PartitionStrategy"

		c, err := GetFullConfigByDefault(&Config{
			Endpoints: globalConfig.Endpoints,
		})
		assert.NoError(t, err)
		assert.Equal(t,
			reflect.TypeOf(sarama.NewHashPartitioner(topic)).String(),
			reflect.TypeOf(c.Producer.Partitioner(topic)).String(),
		)

		c, err = GetFullConfigByDefault(&Config{
			Endpoints: globalConfig.Endpoints,
			Producer: &ProducerConfig{
				PartitionStrategy: ProducerPartitionStrategyManual,
			},
		})
		assert.NoError(t, err)
		assert.Equal(t,
			reflect.TypeOf(sarama.NewManualPartitioner(topic)).String(),
			reflect.TypeOf(c.Producer.Partitioner(topic)).String(),
		)

		c, err = GetFullConfigByDefault(&Config{
			Endpoints: globalConfig.Endpoints,
			Producer: &ProducerConfig{
				PartitionStrategy: ProducerPartitionStrategyRandom,
			},
		})
		assert.NoError(t, err)
		assert.Equal(t,
			reflect.TypeOf(sarama.NewRandomPartitioner(topic)).String(),
			reflect.TypeOf(c.Producer.Partitioner(topic)).String(),
		)

		c, err = GetFullConfigByDefault(&Config{
			Endpoints: globalConfig.Endpoints,
			Producer: &ProducerConfig{
				PartitionStrategy: ProducerPartitionStrategyRoundRobin,
			},
		})
		assert.NoError(t, err)
		assert.Equal(t,
			reflect.TypeOf(sarama.NewRoundRobinPartitioner(topic)).String(),
			reflect.TypeOf(c.Producer.Partitioner(topic)).String(),
		)

		c, err = GetFullConfigByDefault(&Config{
			Endpoints: globalConfig.Endpoints,
			Producer: &ProducerConfig{
				PartitionStrategy: ProducerPartitionStrategyHash,
			},
		})
		assert.NoError(t, err)
		assert.Equal(t,
			reflect.TypeOf(sarama.NewHashPartitioner(topic)).String(),
			reflect.TypeOf(c.Producer.Partitioner(topic)).String(),
		)
	})

	t.Run("consumer-BalanceStrategy", func(t *testing.T) {
		c, err := GetFullConfigByDefault(&Config{
			Endpoints: globalConfig.Endpoints,
		})
		assert.NoError(t, err)

		c, err = GetFullConfigByDefault(&Config{
			Endpoints: globalConfig.Endpoints,
			Consumer: &ConsumerConfig{
				InitialOffset:   1,
				BalanceStrategy: BalanceStrategyRange,
			},
		})
		assert.NoError(t, err)
		assert.Equal(t, sarama.BalanceStrategyRange, c.Consumer.Group.Rebalance.Strategy)

		c, err = GetFullConfigByDefault(&Config{
			Endpoints: globalConfig.Endpoints,
			Consumer: &ConsumerConfig{
				BalanceStrategy: BalanceStrategyRoundRobin,
			},
		})
		assert.NoError(t, err)
		assert.Equal(t, sarama.BalanceStrategyRoundRobin, c.Consumer.Group.Rebalance.Strategy)
	})
}
