package kafka

import (
	"fmt"
	"net"

	"github.com/IBM/sarama"
	"github.com/pkg/errors"
	"golang.org/x/net/proxy"
)

type proxyDialer struct {
	config *Config
}

func (d *proxyDialer) Dial(network, _ string) (c net.Conn, err error) {
	if len(d.config.Endpoints) < 1 {
		return nil, errors.New("endpoint is empty")
	}
	return net.Dial(network,
		fmt.Sprintf("%s:%d", d.config.Endpoints[0].Address, d.config.Endpoints[0].Port),
	)
}

func newProxyClient(config *Config) *Client {
	client := NewClient(config)

	nativeConfig, err := GetFullConfigByDefault(config)
	if err != nil {
		panic(err)
	}
	nativeConfig.Net.Proxy = struct {
		Enable bool
		Dialer proxy.Dialer
	}{
		Enable: true,
		Dialer: &proxyDialer{
			config: config,
		},
	}

	err = client.ResetFullConfig(nativeConfig)
	if err != nil {
		panic(err)
	}

	return client
}

func prepareMessage(client *Client, message *sarama.ProducerMessage) (partition int32, offset int64, err error) {
	producer, err := client.NewSyncProducer()
	if err != nil {
		return 0, 0, err
	}
	defer producer.Close()
	return producer.SendMessage(message)
}

type asyncConsumerGroupHandler struct {
	SetupFunc   func(session sarama.ConsumerGroupSession) error
	CleanupFunc func(session sarama.ConsumerGroupSession) error
	ConsumeFunc func(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error
}

func (h asyncConsumerGroupHandler) Setup(session sarama.ConsumerGroupSession) error {
	return h.SetupFunc(session)
}

func (h asyncConsumerGroupHandler) Cleanup(session sarama.ConsumerGroupSession) error {
	return h.CleanupFunc(session)
}

func (h asyncConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	return h.ConsumeFunc(session, claim)
}
