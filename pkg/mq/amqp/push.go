package amqp

import (
	"context"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/tracing"

	"github.com/pkg/errors"
	amqp "github.com/rabbitmq/amqp091-go"
)

// PushOption 投递选项
type PushOption struct {
	// 为true时
	// 如果exchange无法找到合适的queue，会将消息返回给生产者
	// 需使用channel的`NotifyReturn`方法监听返回
	// 为false时
	// 直接丢弃消息
	Mandatory bool
	// 为true时
	// 如果exchange绑定的queue上没有消费者，则不会投递
	// 若所有queue上均没有消费者，会将消息返回给生产者
	// 需使用channel的`NotifyReturn`方法监听返回
	// 为false时
	// 直接投递消息
	Immediate bool
}

// UnsafePush 发送消息，不会确认
func (session *Session) UnsafePush(ctx context.Context, msg *amqp.Publishing, opt PushOption) error {
	if !session.config.DisableConfirmMode {
		return errors.New("confirm mode is enable, please use `Push` method")
	}
	return session.push(ctx, msg, opt)
}

// Push 发送消息，直到收到确认消息
func (session *Session) Push(ctx context.Context, msg *amqp.Publishing, opt PushOption) error {
	if session.config.DisableConfirmMode {
		return errors.New("confirm mode is disable, please use `UnsafePush` method")
	}

	for {
		// 消息发送
		if err := session.push(ctx, msg, opt); err != nil {
			return err
		}
		// 消息确认
		ack, err := session.waitConfirm(ctx, msg)
		if err != nil {
			return err
		}
		if ack {
			return nil
		}
	}
}

// push 发送消息
func (session *Session) push(ctx context.Context, msg *amqp.Publishing, opt PushOption) (err error) {
	if !session.isReady {
		return ErrNotConnected
	}
	_, err = tracing.GetCurrentSpanFromContext(ctx)
	if err != nil {
		ctx = wrapperContextWithTracerSpan(ctx, "amqp push")
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	info := &spanInfo{
		msg:         msg.Body,
		contentType: msg.ContentType,
		extra:       "push",
	}

	hk := session.before(ctx, nil)
	defer func() {
		session.after(hk, extendSpanInfoWithError(info, err))
	}()

	err = session.ChannelDo(func(ch *amqp.Channel) error {
		return ch.Publish(
			session.config.ExchangeName,
			session.config.RoutingKey,
			opt.Mandatory,
			opt.Immediate,
			*msg,
		)
	})

	return err
}

// waitConfirm 等待消息确认
func (session *Session) waitConfirm(ctx context.Context, msg *amqp.Publishing) (ack bool, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// 服务器消息接收失败错误，仅用于tracing上报
	var rcvFailError error

	hk := session.before(ctx, nil)
	defer func() {
		info := &spanInfo{
			extra:       "wait push ack",
			msg:         msg.Body,
			contentType: msg.ContentType,
		}
		if rcvFailError != nil {
			session.after(hk, extendSpanInfoWithError(info, rcvFailError))
		} else {
			session.after(hk, extendSpanInfoWithError(info, err))
		}
	}()

	// 等待确认
	confirm, ok := <-session.curChannel.GetNotifyConfirm()
	if !ok {
		err = errors.New("current confirm channel is closed")
		return false, err
	}

	// 消息接收成功
	if confirm.Ack {
		return true, nil
	}

	// 消息接收失败
	rcvFailError = errors.New("confirm ack is false")

	return false, nil
}
