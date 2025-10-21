package filewriter

import (
	"fmt"
	"strings"
	"time"
)

const (
	// RotateDaily 按日分割
	RotateDaily = "2006-01-02"
)

// 默认配置
var defaultOption = option{
	RotateFormat: RotateDaily,
	// 默认1G
	MaxSize: 1 << 30,
	// 默认8k
	WriteBufSize:   1024 * 8,
	RotateInterval: 10 * time.Second,
	FlushInterval:  10 * time.Millisecond,
}

// 配置
type option struct {
	// 分割文件的时间格式化模版
	RotateFormat string
	// 最大文件数量
	MaxCount int
	// 单个文件最大大小
	MaxSize int64
	// 写缓冲区大小
	WriteBufSize int
	// 分割检查时间间隔
	RotateInterval time.Duration
	// 写入超时时间
	WriteTimeout time.Duration
	// 刷新时间间隔
	FlushInterval time.Duration
}

// 配置的应用函数
type OptionFunc func(opt *option)

// RotateFormat 切分格式
func RotateFormat(format string) OptionFunc {
	if strings.Contains(format, ".") {
		panic(fmt.Sprintf("rotate format can't contain '.' format: %s", format))
	}
	return func(opt *option) {
		opt.RotateFormat = format
	}
}

// MaxCount 最大文件数量
func MaxCount(n int) OptionFunc {
	return func(opt *option) {
		opt.MaxCount = n
	}
}

// MaxSize 单个文件最大大小
func MaxSize(n int64) OptionFunc {
	return func(opt *option) {
		opt.MaxSize = n
	}
}

// WriteBufferSize 写缓冲区大小
// 如设置过大会导致fw占用较多内存直至程序退出
func WriteBufferSize(n int) OptionFunc {
	return func(opt *option) {
		opt.WriteBufSize = n
	}
}

// RotateInterval 分割检查时间间隔
func RotateInterval(d time.Duration) OptionFunc {
	return func(opt *option) {
		opt.RotateInterval = d
	}
}

// WriteTimeout 写入超时时间
func WriteTimeout(d time.Duration) OptionFunc {
	return func(opt *option) {
		opt.WriteTimeout = d
	}
}

// FlushInterval 刷新时间间隔
func FlushInterval(d time.Duration) OptionFunc {
	return func(opt *option) {
		opt.FlushInterval = d
	}
}
