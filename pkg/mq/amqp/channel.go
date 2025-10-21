package amqp

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

// Channel channel
type Channel struct {
	// 原始channel
	*amqp.Channel
	// 会话是否关闭
	done chan bool
	// 所属连接
	conn *Connection

	// 通知关闭广播
	broadcastClose *NotifyCloseLeader

	// 通知确认收到消息
	notifyConfirm chan amqp.Confirmation
}

// StartConfirmMode 开启确认模式
func (ch *Channel) StartConfirmMode() {
	ch.notifyConfirm = make(chan amqp.Confirmation, 1)
	ch.NotifyPublish(ch.notifyConfirm)
}

// GetNotifyConfirm 获取确认通知
func (ch *Channel) GetNotifyConfirm() <-chan amqp.Confirmation {
	return ch.notifyConfirm
}

// Done 会话是否关闭
func (ch *Channel) Done() <-chan bool {
	return ch.done
}

// GetNotifyClose 获取关闭通知
func (ch *Channel) GetNotifyClose() *NotifyCloseFollower {
	return ch.broadcastClose.AddFollower()
}

// GetConnection 获取连接
func (ch *Channel) GetConnection() *Connection {
	return ch.conn
}
