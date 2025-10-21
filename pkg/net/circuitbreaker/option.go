package circuitbreaker

import (
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/sw"
)

const (
	// DefaultResumeRate 默认恢复比例
	DefaultResumeRate = 0.4
	// DefaultResumeMinSamples 默认恢复最小采样
	DefaultResumeMinSamples = 10

	// DefaultTripRate 默认断开比例
	DefaultTripRate = 0.5
	// DefaultTripMinSamples 默认断开最小采样数
	DefaultTripMinSamples = 10

	// DefaultRetryThreshold 默认重试阈值
	DefaultRetryThreshold = 5
	// DefaultMinBackOffInterval 默认最小退避间隔
	DefaultMinBackOffInterval = time.Millisecond * 100
	// DefaultMaxBackOffInterval 默认最大退避间隔
	DefaultMaxBackOffInterval = time.Second * 5

	// DefaultWindowSlideInterval 默认窗口滑动间隔
	DefaultWindowSlideInterval = time.Second
	// DefaultWindowBucketCount 默认窗口桶数量
	DefaultWindowBucketCount = 10
)

// Options 配置
type Options struct {
	// ShouldTrip 触发断路函数
	ShouldTrip TripFunc
	// ShouldResume 关闭断路函数
	ShouldResume ShouldResume
	// ShouldRetry 断路重试接口
	ShouldRetry ShouldRetry
	// WindowSlideInterval 滑动窗口滑动间隔
	WindowSlideInterval time.Duration
	// WindowBucketCount 滑动窗口覆盖的桶数量
	WindowBucketCount int
}

// NewBreakerWithOptions 通过配置新建断路器
func NewBreakerWithOptions(options *Options) *Breaker {
	if options == nil {
		options = &Options{}
	}

	if options.ShouldResume == nil {
		options.ShouldResume = RateResumeFunc(DefaultResumeRate, DefaultResumeMinSamples)
	}

	if options.ShouldTrip == nil {
		options.ShouldTrip = RateTripFunc(DefaultTripRate, DefaultTripMinSamples)
	}

	if options.ShouldRetry == nil {
		options.ShouldRetry = NewThresholdRequestRetry(
			DefaultRetryThreshold,
			NewExponentialBackOff(DefaultMinBackOffInterval, DefaultMaxBackOffInterval),
		)
	}

	if options.WindowSlideInterval == 0 {
		options.WindowSlideInterval = DefaultWindowSlideInterval
	}

	if options.WindowBucketCount == 0 {
		options.WindowBucketCount = DefaultWindowBucketCount
	}

	return &Breaker{
		ShouldTrip:               options.ShouldTrip,
		ShouldResume:             options.ShouldResume,
		ShouldRetry:              options.ShouldRetry,
		consecutiveFailuresCount: 0,
		consecutiveSuccessCount:  0,
		lastRequestTime:          0,
		lastRequestSuccessTime:   0,
		lastRequestFailTime:      0,
		counts:                   sw.NewSlidingWindow(options.WindowSlideInterval, options.WindowBucketCount),
	}
}

// NewBreaker 新建断路器
func NewBreaker() *Breaker {
	return NewBreakerWithOptions(nil)
}

// NewThresholdBreaker 新建阀值断路器
func NewThresholdBreaker(threshold int64) *Breaker {
	return NewBreakerWithOptions(&Options{
		ShouldTrip: ThresholdTripFunc(threshold),
	})
}

// NewConsecutiveBreaker 新建连续断路器
func NewConsecutiveBreaker(threshold int64) *Breaker {
	return NewBreakerWithOptions(&Options{
		ShouldTrip: ConsecutiveTripFunc(threshold),
	})
}

// NewRateBreaker 新建比例断路器
func NewRateBreaker(rate float64, minSamples int64) *Breaker {
	return NewBreakerWithOptions(&Options{
		ShouldTrip: RateTripFunc(rate, minSamples),
	})
}
