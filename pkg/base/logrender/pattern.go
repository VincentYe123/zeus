package render

import (
	"bytes"
	"fmt"
	"io"
	"sync"
	"time"
)

// PatternFunc 模版函数
type PatternFunc func(args PatternArgs) PatternResult

// AggregatePatternFunc 汇总模版函数
func AggregatePatternFunc(aggKey string, patternList []PatternFunc) PatternFunc {
	return func(args PatternArgs) PatternResult {
		m := make(map[string]interface{})

		for _, f := range patternList {
			res := f(args)
			if !res.IsSkip() {
				m[res.Key] = res.Value
			}
		}

		return NewPatternResult(aggKey, m)
	}
}

// PatternArgs 模版参数
type PatternArgs map[string]interface{}

// GetOrDefault 获取参数或默认值
func (args PatternArgs) GetOrDefault(key string, defaultValue interface{}) interface{} {
	value, ok := args[key]
	if !ok {
		return defaultValue
	}
	return value
}

// PatternResultMap 模版函数结果字典
type PatternResultMap map[string]interface{}

// NewPatternResultMap 新建模版函数结果字典
func NewPatternResultMap() PatternResultMap {
	return make(map[string]interface{})
}

// 添加结果
func (m PatternResultMap) Add(r PatternResult) PatternResultMap {
	m[r.Key] = r.Value
	return m
}

// 获取结果
func (m PatternResultMap) Get(key string) (interface{}, bool) {
	v, ok := m[key]
	return v, ok
}

// 模版函数结果
type PatternResult struct {
	// json的key
	Key string
	// 值
	Value interface{}
	// 是否跳过渲染
	skipRender bool
}

// 新建模版函数结果
func NewPatternResult(key string, value interface{}) PatternResult {
	return PatternResult{
		Key:        key,
		Value:      value,
		skipRender: false,
	}
}

// 新建默认模版结果
func DefaultPatternResult() PatternResult {
	return PatternResult{
		skipRender: true,
	}
}

// 是否跳过
func (r PatternResult) IsSkip() bool {
	return r.skipRender
}

// time类型值
func (r PatternResult) TimeValue() time.Time {
	t, ok := r.Value.(time.Time)
	if ok {
		return t
	}
	return time.Time{}
}

// bool类型值
func (r PatternResult) BoolValue() bool {
	b, ok := r.Value.(bool)
	if ok {
		return b
	}
	return false
}

// int类型值
func (r PatternResult) IntValue() int {
	i, ok := r.Value.(int)
	if ok {
		return i
	}
	return 0
}

// int32类型值
func (r PatternResult) Int32Value() int32 {
	i, ok := r.Value.(int32)
	if ok {
		return i
	}
	return 0
}

// int64类型值
func (r PatternResult) Int64Value() int64 {
	i, ok := r.Value.(int64)
	if ok {
		return i
	}
	return 0
}

// string类型值
func (r PatternResult) StringValue() string {
	s, ok := r.Value.(string)
	if ok {
		return s
	}
	return ""
}

// float64类型值
func (r PatternResult) Float64Value() float64 {
	f, ok := r.Value.(float64)
	if ok {
		return f
	}
	return 0
}

// 模版渲染器
type patternRender struct {
	// 渲染函数
	renderChain []func(args PatternArgs, buf *bytes.Buffer) (isRender bool, key string, value interface{})
	// 渲染buffer缓冲池
	renderBufPool sync.Pool
}

// 渲染写入writer中
func (p *patternRender) Render(w io.Writer, d map[string]interface{}) error {
	buf := p.renderBufPool.Get().(*renderBuffer)

	for _, f := range p.renderChain {
		isRender, _, v := f(d, buf.buffer)
		if !isRender {
			buf.buffer.WriteString(fmt.Sprint(v))
		}
	}
	buf.buffer.WriteString("\n")
	buf.writer = w

	// 立即写入
	_, err := buf.buffer.WriteTo(w)
	buf.buffer.Reset()
	p.renderBufPool.Put(buf)

	return err
}

// 获取渲染字符串
func (p *patternRender) RenderString(d map[string]interface{}) string {
	buf := p.renderBufPool.Get().(*renderBuffer)

	for _, f := range p.renderChain {
		isRender, _, v := f(d, buf.buffer)
		if !isRender {
			buf.buffer.WriteString(fmt.Sprint(v))
		}
	}
	buf.buffer.WriteString("\n")

	return buf.buffer.String()
}

// 关闭渲染器
func (p *patternRender) Close() error {
	return nil
}
