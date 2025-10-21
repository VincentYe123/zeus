package amqp

import (
	"context"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/log"

	"github.com/pkg/errors"
	amqp "github.com/rabbitmq/amqp091-go"
)

// ConsumeOption 消费选项
type ConsumeOption struct {
	// 消费者名称
	ConsumerName string
	// 为true时
	// 将消息发送给消费者后，就会从内存中删除
	// 为false时
	// 若某个消费者没有回复，将会发送给其他消费者
	AutoAck bool
	// 为true时
	// 只能有一个消费者，其他消费者连接时会报错
	// 为false时
	// 无限制
	Exclusive bool
	// 为true时
	// 无需等待服务器确认，即可进行下个操作
	// 若无法消费，将会报错，并且关闭channel
	// 为false时
	// 等待服务器确认
	NoWait bool
	// 额外参数
	Args amqp.Table

	// 每次服务器在收到ack前，发送给消费者消息的最大数量
	PrefetchCount int
	// 每次服务器在收到ack前，刷新到网络的最大字节大小
	PrefetchSize int
	// 为true时
	// 则应用该连接上的所有channel
	// 为false时
	// 则只应用当前channel
	Global bool
	// ConsumeInitDo 高级选项：消费者初始函数
	// nil时使用defaultConsumerInitFunc
	ConsumeInitDo ConsumeInitFunc
}

// ConsumerInitFunc 消费者初始化函数
type ConsumerInitFunc func(ch *Channel, opt ConsumeOption) (<-chan amqp.Delivery, error)

// ConsumeFunc 消费函数
type ConsumeFunc func(context.Context, amqp.Delivery) error

// 消费者序列
var consumerSeq uint64

// 消费者tag最长限制
const consumerTagLengthMax = 0xFF

type ConsumeInitFunc func(session *Session, ch *Channel, opt ConsumeOption) (<-chan amqp.Delivery, error)

// 默认消费者初始化函数
var defaultConsumerInitFunc = func(session *Session, ch *Channel, opt ConsumeOption) (<-chan amqp.Delivery, error) {
	err := ch.QueueBind(
		session.config.QueueName,
		session.config.RoutingKey,
		session.config.ExchangeName,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	// 设置通道消费速度
	err = ch.Qos(opt.PrefetchCount, opt.PrefetchSize, opt.Global)
	if err != nil {
		return nil, err
	}

	return ch.Consume(
		session.config.QueueName,
		opt.ConsumerName,
		opt.AutoAck,
		opt.Exclusive,
		false,
		opt.NoWait,
		opt.Args,
	)
}

// NoAutoAckConsumeStream 获取非自动回复消费流
func (session *Session) NoAutoAckConsumeStream(ctx context.Context, consumeFunc ConsumeFunc, opt ConsumeOption) error {
	if opt.AutoAck {
		return errors.New("config `AutoAck` is enable, please use other method")
	}

	// 确定真实初始化函数
	consumeInitDo := defaultConsumerInitFunc
	if opt.ConsumeInitDo != nil {
		consumeInitDo = opt.ConsumeInitDo
	}

	consumeInit := func(ch *Channel, opt ConsumeOption) (<-chan amqp.Delivery, error) {
		return consumeInitDo(session, ch, opt)
	}

	return session.stream(ctx, consumeInit, consumeFunc, opt)
}

// SingleConsumeStream 简单获取消费流
func (session *Session) SingleConsumeStream(ctx context.Context, consumeFunc ConsumeFunc, opt ConsumeOption) error {
	if opt.PrefetchCount == 0 {
		opt.PrefetchCount = 1
		log.Infoc(ctx, "init prefetch count")
	}

	opt.AutoAck = true
	log.Infoc(ctx, "set consume option auto ack to true")

	// 确定真实初始化函数
	consumeInitDo := defaultConsumerInitFunc
	if opt.ConsumeInitDo != nil {
		consumeInitDo = opt.ConsumeInitDo
	}

	consumeInit := func(ch *Channel, opt ConsumeOption) (<-chan amqp.Delivery, error) {
		return consumeInitDo(session, ch, opt)
	}

	return session.stream(ctx, consumeInit, consumeFunc, opt)
}

// Stream 通道消息消费流
func (session *Session) Stream(ctx context.Context, consumeFunc ConsumeFunc, opt ConsumeOption) error {
	return session.stream(ctx,
		func(ch *Channel, opt ConsumeOption) (<-chan amqp.Delivery, error) {
			return ch.Consume(
				session.config.QueueName,
				opt.ConsumerName,
				opt.AutoAck,
				opt.Exclusive,
				false,
				opt.NoWait,
				opt.Args,
			)
		},
		consumeFunc, opt)
}

// stream 消费流
func (session *Session) stream(ctx context.Context, initFunc ConsumerInitFunc, consumeFunc ConsumeFunc, opt ConsumeOption) error {
	if !session.isReady {
		return ErrNotConnected
	}
	if opt.ConsumerName == "" {
		opt.ConsumerName = getUniqueConsumerTag()
	}

	var (
		err               error
		curChannel        *Channel
		msgChannel        = make(<-chan amqp.Delivery)
		notifyStreamClose = session.notifyStreamClose()
		notifyInitChannel = session.notifyInitChannel
	)

	for {
		select {
		// 监听会话流
		case <-notifyStreamClose:
			info := &spanInfo{
				extra:        "consumer cancel",
				consumerName: opt.ConsumerName,
			}
			c := wrapperContextWithTracerSpan(ctx, "amqp server connect")
			hk := session.before(c, nil)
			err = session.channelDo(curChannel, func(ch *Channel) error {
				return ch.Cancel(opt.ConsumerName, false)
			})
			session.after(hk, extendSpanInfoWithError(info, err))
			return err
		// 监听channel初始化
		// 避免断连，导致旧channel不可用
		case ch := <-notifyInitChannel:
			if ch == nil {
				notifyInitChannel = session.notifyInitChannel
				continue
			}

			curChannel = ch
			info := &spanInfo{
				extra:        "consumer init",
				consumerName: opt.ConsumerName,
			}
			c := wrapperContextWithTracerSpan(ctx, "amqp channel connect")
			hk := session.before(c, nil)
			err = session.channelDo(ch, func(ch *Channel) error {
				msgChannel, err = initFunc(ch, opt)
				if err != nil {
					return err
				}
				return nil
			})
			session.after(hk, extendSpanInfoWithError(info, err))

			if err != nil {
				return err
			}
		// 监听消息&处理消息
		case d, ok := <-msgChannel:
			if !ok {
				continue
			}
			info := &spanInfo{
				extra:        "consume",
				consumerName: opt.ConsumerName,
				msg:          d.Body,
				contentType:  d.ContentType,
			}
			c := wrapperContextWithTracerSpan(ctx, "amqp consumer")
			hk := session.before(c, nil)
			err = session.ChannelDo(func(ch *amqp.Channel) error {
				return consumeFunc(c, d)
			})
			session.after(hk, extendSpanInfoWithError(info, err))
		}
	}
}
