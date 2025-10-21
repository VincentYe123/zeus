package amqp

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
	amqp "github.com/rabbitmq/amqp091-go"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

// Session 会话
type Session struct {
	// ID
	id string
	// 会话配置文件
	config *SessionConfig

	// 钩子管理器
	manager *hook.Manager
	// 连接
	curConnection *Connection
	// channel通道
	curChannel *Channel

	// 会话是否关闭
	done chan bool
	// 通知消费流关闭
	notifyStreamCloses []chan bool
	// 通知通道初始化
	notifyInitChannel chan *Channel

	// 通道是否可用
	isReady bool
}

var (
	// ErrNotConnected 连接错误
	ErrNotConnected = errors.New("not connected to a server")
	// ErrCloseNotReady 关闭未就绪的连接错误
	ErrCloseNotReady = errors.New("can't close not ready channel or connection")
	// ErrCurrentChannelClosed channel已关闭错误
	ErrCurrentChannelClosed = errors.New("current channel closed")
	// ErrCurrentConnectionClosed 连接已关闭错误
	ErrCurrentConnectionClosed = errors.New("current connection closed")
)

// connectionDo 基于amqp服务器连接操作
func (session *Session) connectionDo(conn *Connection, f func(conn *Connection) error) (err error) {
	ctx := wrapperContextWithTracerSpan(context.Background(), "amqp connectionDo")
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	hk := session.before(ctx, nil)
	defer func() {
		session.after(hk, buildSimpleSpanInfo("connectionDo", err))
	}()

	// 监听服务器连接
	connClose := conn.GetNotifyClose()
	defer connClose.StopReceive()

	// 监听业务逻辑
	finish := make(chan error)
	go func() {
		finish <- f(conn)
	}()

	select {
	case e := <-connClose.Receive():
		err = ErrCurrentConnectionClosed
		if e != nil {
			err = errors.Wrapf(ErrCurrentConnectionClosed, "%s", e)
		}
	case err = <-finish:
	}
	return err
}

func (session *Session) ConnectionDo(f func(conn *amqp.Connection) error) error {
	if !session.isReady {
		return ErrNotConnected
	}
	return session.connectionDo(session.curConnection, func(conn *Connection) error {
		return f(conn.Connection)
	})
}

func (session *Session) channelDo(ch *Channel, f func(ch *Channel) error) error {
	connClose := ch.GetConnection().GetNotifyClose()
	defer connClose.StopReceive()

	chClose := ch.GetNotifyClose()
	defer chClose.StopReceive()

	finish := make(chan error)
	go func() {
		finish <- f(ch)
	}()

	select {
	case err := <-finish:
		return err
	case err := <-connClose.Receive():
		if err != nil {
			return errors.Wrapf(ErrCurrentConnectionClosed, "%s", err)
		}
		return ErrCurrentConnectionClosed
	case err := <-chClose.Receive():
		if err != nil {
			return errors.Wrapf(ErrCurrentChannelClosed, "%s", err)
		}
		return ErrCurrentChannelClosed
	}
}

// ChannelDo 基于频道操作
func (session *Session) ChannelDo(f func(ch *amqp.Channel) error) error {
	if !session.isReady {
		return ErrNotConnected
	}
	return session.channelDo(session.curChannel, func(ch *Channel) error {
		return f(ch.Channel)
	})
}

// connectAMQPServer 连接AMQP服务器
func (session *Session) connectAMQPServer(addr string) (conn *Connection, err error) {
	ctx := wrapperContextWithTracerSpan(context.Background(), "connectAMQPServer")
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	hk := session.before(ctx, nil)
	defer func() {
		session.after(hk, buildSimpleSpanInfo("connectAMQPServer", err))
	}()

	conn, err = NewConnection(addr, session.done)
	if err != nil {
		return nil, err
	}
	session.curConnection = conn
	return conn, nil
}

// handleReconnect 处理重连
func (session *Session) handleReconnect(addr string) {
	for {
		// 重置会话状态
		session.resetState(false, "connectAMQPServer start")
		// 开启链接
		conn, err := session.connectAMQPServer(addr)
		// 连接错误
		if err != nil {
			select {
			case <-session.done:
				return
			case <-time.After(time.Duration(session.config.ReconnectDelay)):
			}
			continue
		}
		// 初始化
		if done := session.handleReInit(conn); done {
			break
		}
	}
}

// resetState 重置会话状态
func (session *Session) resetState(isReady bool, extraInfo string) {
	ctx := wrapperContextWithTracerSpan(context.Background(), "amqp reset state")
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	hk := session.before(ctx, nil)
	session.isReady = isReady
	session.after(hk, &spanInfo{extra: fmt.Sprintf("reset state: %v %s", session.isReady, extraInfo)})
}

// stopReceive 停止会话频道监听
func (session *Session) stopReceive(info *spanInfo) {
	ctx := wrapperContextWithTracerSpan(context.Background(), "amqp stop receive")
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	hk := session.before(ctx, nil)
	chClose := session.curChannel.GetNotifyClose()
	if chClose != nil {
		chClose.StopReceive()
	}
	session.after(hk, info)
}

// declareQueue 声明队列
func (session *Session) declareQueue(ch *Channel) (err error) {
	ctx := wrapperContextWithTracerSpan(context.Background(), "amqp declare queue")
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	hk := session.before(ctx, nil)
	defer func() {
		session.after(hk, buildSimpleSpanInfo("declareQueue", err))
	}()

	if session.config.Passive {
		_, err = ch.QueueDeclarePassive(
			session.config.QueueName,
			session.config.Durable,
			session.config.AutoDelete,
			session.config.Exclusive,
			session.config.NoWait,
			session.config.Args,
		)
	} else {
		_, err = ch.QueueDeclare(
			session.config.QueueName,
			session.config.Durable,
			session.config.AutoDelete,
			session.config.Exclusive,
			session.config.NoWait,
			session.config.Args,
		)
	}
	return err
}

// init 初始化会话
// - 建立频道链接
// - 声明队列
func (session *Session) init(conn *Connection) (err error) {
	// 1. 建立链接频道链接
	err = session.connectionDo(conn, func(conn *Connection) error {
		ch, e := conn.NewChannel()
		if e != nil {
			return e
		}
		session.curChannel = ch
		return nil
	})
	if err != nil {
		return err
	}

	// 2.初始化
	// - 频道置为confirm模式
	// - 声明队列
	// - 初始化监听管道
	ctx := wrapperContextWithTracerSpan(context.Background(), "amqp init channel")
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	hk := session.before(ctx, nil)
	defer func() {
		session.after(hk, buildSimpleSpanInfo("init channel", err))
	}()

	err = session.channelDo(session.curChannel, func(ch *Channel) error {
		err = ch.Confirm(false)
		if err != nil {
			return err
		}

		err = session.declareQueue(ch)
		if err != nil {
			return err
		}

		if !session.config.DisableConfirmMode {
			ch.StartConfirmMode()
		}

		if session.notifyInitChannel != nil {
			close(session.notifyInitChannel)
		}
		session.notifyInitChannel = make(chan *Channel, 1)
		session.notifyInitChannel <- ch

		return nil
	})

	return err
}

// handleReInit 处理重新初始化
func (session *Session) handleReInit(conn *Connection) bool {
	connClose := conn.GetNotifyClose()
	defer connClose.StopReceive()

	for {
		// 重置会话状态
		session.resetState(false, "init channel start")
		// 初始化
		err := session.init(conn)
		// 初始化错误
		if err != nil {
			if errors.Is(err, ErrCurrentConnectionClosed) || errors.Is(err, amqp.ErrClosed) {
				return false
			}

			select {
			case <-session.done:
				return true
			case <-time.After(time.Duration(session.config.ReInitDelay)):
			}

			continue
		}
		// 重置会话状态
		session.resetState(true, "init channel success")
		// 监听会话状态
		select {
		// 会话正常结束
		case <-session.done:
			return true
		// 会话服务器连接中断
		case e := <-connClose.Receive():
			session.stopReceive(&spanInfo{
				extra: "connection closed, need reconnect",
				err:   e,
			})
			return false
		// 会话频道链接中断 -> 循环重启会话
		case e := <-session.curChannel.GetNotifyClose().Receive():
			session.stopReceive(&spanInfo{
				extra: "channel closed, rerun init",
				err:   e,
			})
		}
	}
}

// IsReady 是否就绪
func (session *Session) IsReady() bool {
	return session.isReady
}

// GetConfig 获取配置文件
func (session *Session) GetConfig() *SessionConfig {
	return session.config
}

// notifyStreamClose 通知流关闭
func (session *Session) notifyStreamClose() chan bool {
	c := make(chan bool)
	session.notifyStreamCloses = append(session.notifyStreamCloses, c)
	return c
}

// CloseStream 关闭所有消费流
func (session *Session) CloseStream() {
	for _, c := range session.notifyStreamCloses {
		close(c)
	}
	session.notifyStreamCloses = nil
}

// CloseChannel 关闭当前channel
func (session *Session) CloseChannel() error {
	defer func() {
		session.isReady = false
	}()

	if !session.isReady {
		return ErrCloseNotReady
	}

	err := session.curChannel.Close()
	if err != nil {
		return err
	}

	return nil
}

// Close 关闭会话
func (session *Session) Close() error {
	defer func() {
		// 通知关闭
		close(session.done)

		session.isReady = false
		session.manager.Close()
	}()

	if !session.isReady {
		return ErrCloseNotReady
	}

	session.CloseStream()
	err := session.curConnection.Close()
	if err != nil {
		return err
	}

	return nil
}

// before 操作前执行
func (session *Session) before(ctx context.Context, _ *spanInfo) *hook.Hook {
	return session.manager.CreateHook(ctx).ProcessPreHook()
}

// after 操作后执行
func (session *Session) after(hk *hook.Hook, spanInfo *spanInfo) {
	hk.AddArg("extra", spanInfo.extra)

	if spanInfo.consumerName != "" {
		hk.AddArg("consumer_name", spanInfo.consumerName)
	}
	if spanInfo.contentType != "" {
		hk.AddArg("content_type", spanInfo.contentType)
	}
	if spanInfo.msg != nil {
		hk.AddArg("body", spanInfo.msg)
	}
	if spanInfo.err != nil {
		hk = hk.AddArg(render.ErrorArgKey, spanInfo.err)
	}

	hk.ProcessAfterHook()
}
