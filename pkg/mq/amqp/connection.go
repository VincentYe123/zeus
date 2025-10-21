package amqp

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

// Connection 连接
type Connection struct {
	// 原始连接
	*amqp.Connection
	// 会话是否关闭
	done chan bool

	// 通知关闭广播
	broadcastClose *NotifyCloseLeader
}

// NewConnection 新建连接
func NewConnection(addr string, done chan bool) (*Connection, error) {
	originConn, err := amqp.Dial(addr)
	if err != nil {
		return nil, err
	}

	conn := &Connection{
		Connection: originConn,
		done:       done,
	}
	conn.broadcastClose = NewNotifyCloseLeader(conn)
	// 开启关闭通知广播
	go conn.broadcastClose.StartBroadcast()

	return conn, nil
}

// Done 会话是否关闭
func (conn *Connection) Done() <-chan bool {
	return conn.done
}

// GetNotifyClose 获取关闭通知
func (conn *Connection) GetNotifyClose() *NotifyCloseFollower {
	return conn.broadcastClose.AddFollower()
}

// NewChannel 新建channel
func (conn *Connection) NewChannel() (*Channel, error) {
	originCh, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	ch := &Channel{
		Channel: originCh,
		conn:    conn,
		done:    conn.done,
	}
	ch.broadcastClose = NewNotifyCloseLeader(ch)
	// 开启关闭通知广播
	go ch.broadcastClose.StartBroadcast()

	return ch, nil
}
