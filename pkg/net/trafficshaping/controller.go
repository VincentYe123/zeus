package trafficshaping

import (
	"math"
	"sync"
	"time"
)

// 控制器接口
type Controller interface {
	// 校验
	Check(p *Pipeline, r *Rule) *Result
}

// 拒绝控制器
type RejectController struct{}

func (c *RejectController) Check(p *Pipeline, r *Rule) *Result {
	if r.ControlBehavior != Reject {
		return DefaultResult()
	}

	var curCount int64
	if r.Type == QPS {
		curCount = p.QPS()
	} else if r.Type == Concurrency {
		curCount = p.ConcurrentCount()
	}

	if float64(curCount+1) > r.Limit {
		return RejectResult()
	}
	return DefaultResult()
}

func NewRejectController() *RejectController {
	return &RejectController{}
}

// 等待控制器
type WaitingController struct {
	lastPassedTime int64
	mux            sync.Mutex
}

func (c *WaitingController) Check(p *Pipeline, r *Rule) *Result {
	if r.ControlBehavior != Waiting {
		return DefaultResult()
	}
	c.mux.Lock()
	defer c.mux.Unlock()

	curTime := time.Now().UnixNano()
	interval := int64(math.Ceil(float64(time.Second) / r.Limit))

	expectedTime := c.lastPassedTime + interval
	if expectedTime <= curTime {
		c.lastPassedTime = curTime
		return DefaultResult()
	}

	maxWaitingTime := r.MaxWaitingTime.Nanoseconds()
	waitingTime := expectedTime - curTime
	if maxWaitingTime != 0 && waitingTime > maxWaitingTime {
		return RejectResult()
	}
	c.lastPassedTime = expectedTime

	return WaitingResult(time.Duration(waitingTime))
}

func NewWaitingController() *WaitingController {
	return &WaitingController{}
}
