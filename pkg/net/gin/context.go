package gin

import (
	_context "context"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"

	"github.com/gin-gonic/gin"
)

var _ _context.Context = &Context{}

type Context struct {
	*gin.Context
}

func (c *Context) Value(key interface{}) interface{} {
	if keyKey, ok := key.(context.Key); ok {
		val, _ := c.Get(keyKey)
		return val
	}
	return c.Context.Value(key)
}

func (c *Context) Set(key context.Key, value interface{}) {
	c.Context.Set(key.ToString(), value)
}

func (c *Context) Get(key context.Key) (interface{}, bool) {
	return c.Context.Get(key.ToString())
}

func (c *Context) MustGet(key context.Key) interface{} {
	return c.Context.MustGet(key.ToString())
}

func (c *Context) GetString(key context.Key) string {
	return c.Context.GetString(key.ToString())
}

func (c *Context) GetBool(key context.Key) bool {
	return c.Context.GetBool(key.ToString())
}

func (c *Context) GetInt(key context.Key) int {
	return c.Context.GetInt(key.ToString())
}

func (c *Context) GetInt64(key context.Key) int64 {
	return c.Context.GetInt64(key.ToString())
}

func (c *Context) GetUint(key context.Key) uint {
	return c.Context.GetUint(key.ToString())
}

func (c *Context) GetUint64(key context.Key) uint64 {
	return c.Context.GetUint64(key.ToString())
}

func (c *Context) GetFloat64(key context.Key) float64 {
	return c.Context.GetFloat64(key.ToString())
}

func (c *Context) GetTime(key context.Key) time.Time {
	return c.Context.GetTime(key.ToString())
}

func (c *Context) GetDuration(key context.Key) time.Duration {
	return c.Context.GetDuration(key.ToString())
}

func (c *Context) GetStringSlice(key context.Key) []string {
	return c.Context.GetStringSlice(key.ToString())
}

func (c *Context) GetStringMap(key context.Key) map[string]interface{} {
	return c.Context.GetStringMap(key.ToString())
}

func (c *Context) GetStringMapString(key context.Key) map[string]string {
	return c.Context.GetStringMapString(key.ToString())
}

func (c *Context) GetStringMapStringSlice(key context.Key) map[string][]string {
	return c.Context.GetStringMapStringSlice(key.ToString())
}

func FromOriginContext(c *gin.Context) *Context {
	return &Context{
		Context: c,
	}
}

func (c *Context) Header(key, val string) {
	if val == "" {
		c.Context.Writer.Header().Del(key)
		return
	}

	c.Context.Writer.Header().Set(key, val)
}
