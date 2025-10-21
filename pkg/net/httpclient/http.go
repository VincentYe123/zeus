package httpclient

import (
	"github.com/pkg/errors"
)

// 新建http客户端
func NewHTTPClient(c *Config) (client *Client) {
	if c == nil {
		panic("http client config is nil")
	}
	if c.RequestTimeout == 0 {
		panic("http client must be set request timeout")
	}
	if c.BreakerMinSample < 0 {
		panic("breaker min sample is invalid")
	}
	if c.BreakerRate > 1.0 || c.BreakerRate < 0 {
		panic("breaker rate is invalid")
	}

	client, err := Open(c)
	if err != nil {
		panic(errors.Wrap(err, "open http client error"))
	}
	return client
}
