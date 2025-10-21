package httpclient

import (
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
)

// CloneOption 客户端克隆选项
type CloneOption interface {
	Apply(*Client)
}

// TimeoutOption 超时选项
type TimeoutOption struct {
	timeout time.Duration
}

// WithTimeout 设置超时时间
func WithTimeout(timeout time.Duration) CloneOption {
	return &TimeoutOption{timeout: timeout}
}

func (o *TimeoutOption) Apply(client *Client) {
	client.conf.RequestTimeout = ctime.Duration(o.timeout)
	client.client.Timeout = o.timeout
}
