package ratelimiter

import (
	"math"
	"time"
)

const (
	defaultBase      = 2
	defaultMaxDelay  = 2 * time.Second
	defaultBaseDelay = 1 * time.Second
)

type RateLimiter interface {
	When(item interface{}) time.Duration
	Forget(item interface{})
	NumRequeues(item interface{}) int
}

type SimpleExponentialRateLimiter struct {
	baseDelay   time.Duration
	maxDelay    time.Duration
	numRequeues int
}

var _ RateLimiter = &SimpleExponentialRateLimiter{}

// DefaultSimpleExponentialRateLimiter 默认简单指数式限流器，不支持并发使用
func DefaultSimpleExponentialRateLimiter() RateLimiter {
	return NewSimpleExponentialRateLimiter(defaultBaseDelay, defaultMaxDelay)
}

func NewSimpleExponentialRateLimiter(baseDelay, maxDelay time.Duration) RateLimiter {
	return &SimpleExponentialRateLimiter{
		baseDelay:   baseDelay,
		maxDelay:    maxDelay,
		numRequeues: 0,
	}
}

func (rl *SimpleExponentialRateLimiter) When(_ interface{}) time.Duration {
	exp := rl.numRequeues
	rl.numRequeues++
	backoff := float64(rl.baseDelay.Nanoseconds()) * math.Pow(defaultBase, float64(exp))
	if backoff > math.MaxInt64 {
		return rl.maxDelay
	}
	delay := time.Duration(backoff)
	if delay > rl.maxDelay {
		return rl.maxDelay
	}
	return delay
}

func (rl *SimpleExponentialRateLimiter) Forget(_ interface{}) {
}

func (rl *SimpleExponentialRateLimiter) NumRequeues(_ interface{}) int {
	return rl.numRequeues
}
