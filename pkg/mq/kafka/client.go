package kafka

import (
	"fmt"

	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"

	"github.com/IBM/sarama"
)

// Client 客户端
type Client struct {
	// 基础配置文件
	config *Config
	// 完整配置文件
	nativeConfig *sarama.Config
	// 客户端
	sarama.Client
}

// 获取endpoints
func getAddr(endpoints []*EndpointConfig) []string {
	addr := make([]string, 0)
	for _, endpoint := range endpoints {
		addr = append(addr, fmt.Sprintf("%s:%d", endpoint.Address, endpoint.Port))
	}
	return addr
}

// NewNativeClient 新建原始客户端
func NewNativeClient(endpoints []*EndpointConfig, config *sarama.Config) (client *Client) {
	client = new(Client)
	client.nativeConfig = config

	kafkaClient, err := sarama.NewClient(getAddr(endpoints), config)
	if err != nil {
		panic(err)
	}
	client.Client = kafkaClient

	return client
}

// NewClient 新建客户端
func NewClient(config *Config) (client *Client) {
	if config == nil {
		panic("kafka config is nil")
	}
	if config.Config == nil {
		config.Config = &render.Config{}
	}
	if config.Config.StdoutPattern == "" {
		config.Config.StdoutPattern = defaultPattern
	}
	if config.Config.OutPattern == "" {
		config.Config.OutPattern = defaultPattern
	}
	if config.Config.OutFile == "" {
		config.Config.OutFile = _infoFile
	}

	sarama.Logger = newLogger(config)

	nativeConfig, err := GetFullConfigByDefault(config)
	if err != nil {
		panic(err)
	}

	client = NewNativeClient(config.Endpoints, nativeConfig)
	client.config = config

	return client
}

// NewAsyncProducer 新建异步生产者
func (c *Client) NewAsyncProducer() (sarama.AsyncProducer, error) {
	return sarama.NewAsyncProducerFromClient(c)
}

// NewSyncProducer 新建同步生产者
func (c *Client) NewSyncProducer() (sarama.SyncProducer, error) {
	return sarama.NewSyncProducerFromClient(c)
}

// NewConsumer 新建单个消费者
func (c *Client) NewConsumer() (sarama.Consumer, error) {
	return sarama.NewConsumerFromClient(c)
}

// NewConsumerGroup 新建消费组
func (c *Client) NewConsumerGroup(groupID string) (sarama.ConsumerGroup, error) {
	return sarama.NewConsumerGroupFromClient(groupID, c)
}

// GetFullConfig 获取完整配置文件
func (c *Client) GetFullConfig() *sarama.Config {
	return c.nativeConfig
}

// ResetFullConfig 重设完整配置文件
func (c *Client) ResetFullConfig(config *sarama.Config) error {
	kafkaClient, err := sarama.NewClient(getAddr(c.config.Endpoints), config)
	if err != nil {
		return err
	}

	c.Client = kafkaClient
	return nil
}

// Close 关闭客户端
func (c *Client) Close() error {
	return c.Client.Close()
}
