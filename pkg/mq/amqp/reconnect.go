package amqp

import (
	"sync"

	"github.com/gofrs/uuid/v5"
	amqp "github.com/rabbitmq/amqp091-go"
)

// NotifyCloseFollowerController 关闭通知跟随者的控制接口
type NotifyCloseFollowerController interface {
	// RemoveFollower 移除指定跟随者
	RemoveFollower(name string)
}

// NotifyCloseFollower 关闭通知跟随者
type NotifyCloseFollower struct {
	// 跟随者chan
	followerChan chan *amqp.Error
	// 名称
	name string
	// 控制器
	ctl NotifyCloseFollowerController
}

// NewNotifyCloseFollower 新建关闭通知跟随者
func NewNotifyCloseFollower(ctl NotifyCloseFollowerController) *NotifyCloseFollower {
	id := uuid.Must(uuid.NewV4()).String()
	c := make(chan *amqp.Error, 1)
	return &NotifyCloseFollower{
		followerChan: c,
		name:         id,
		ctl:          ctl,
	}
}

func (c *NotifyCloseFollower) Name() string {
	return c.name
}

func (c *NotifyCloseFollower) close() {
	close(c.followerChan)
}

// send 发送channel消息
func (c *NotifyCloseFollower) send(e *amqp.Error) {
	c.followerChan <- e
}

// Receive 接受channel消息
func (c *NotifyCloseFollower) Receive() <-chan *amqp.Error {
	return c.followerChan
}

// StopReceive 停止接受channel消息
func (c *NotifyCloseFollower) StopReceive() {
	c.ctl.RemoveFollower(c.name)
}

// NotifyCloseLeaderController 关闭通知领导者者的控制接口
type NotifyCloseLeaderController interface {
	// NotifyClose 设置关闭通知
	NotifyClose(chan *amqp.Error) chan *amqp.Error
	// Done 会话是否关闭
	Done() <-chan bool
}

// NotifyCloseLeader 关闭通知领导者
// 由leader监听原始关闭通知，并通过广播机制，通知给所有的follower
// 避免每次需要监听连接关闭时，都去调用通知方法，造成内存泄漏
type NotifyCloseLeader struct {
	// 领导者者chan
	leaderChan chan *amqp.Error
	// 跟随者
	followers sync.Map
	// 控制器
	ctl NotifyCloseLeaderController
}

// NewNotifyCloseLeader 关闭通知领导者
func NewNotifyCloseLeader(ctl NotifyCloseLeaderController) *NotifyCloseLeader {
	c := &NotifyCloseLeader{
		leaderChan: make(chan *amqp.Error, 1),
		ctl:        ctl,
	}
	c.ctl.NotifyClose(c.leaderChan)
	return c
}

// RemoveFollower 移除跟随者
func (c *NotifyCloseLeader) RemoveFollower(name string) {
	c.followers.Delete(name)
}

// AddFollower 添加跟随者
func (c *NotifyCloseLeader) AddFollower() *NotifyCloseFollower {
	item := NewNotifyCloseFollower(c)
	c.followers.Store(item.Name(), item)
	return item
}

// reset 重置
func (c *NotifyCloseLeader) reset() {
	c.followers.Range(func(key, value interface{}) bool {
		c.followers.Delete(key)
		return true
	})
}

// StartBroadcast 开启广播
func (c *NotifyCloseLeader) StartBroadcast() {
	for {
		select {
		case err := <-c.leaderChan:
			c.followers.Range(func(key, value interface{}) bool {
				item := value.(*NotifyCloseFollower)
				if err == nil {
					item.close()
				} else {
					item.send(err)
				}
				return true
			})
			if err == nil {
				c.reset()
				return
			}
		case <-c.ctl.Done():
			c.reset()
			return
		}
	}
}
