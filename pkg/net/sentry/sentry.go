package sentry

import (
	"errors"
	"strconv"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook/logger"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/net"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/slice"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"

	"github.com/getsentry/sentry-go"
)

const (
	// 单个hub最大面包屑数量
	MaxBreadcrumbs = 100
)

var _config *Config

// 初始化sentry
func Init(config *Config) {
	if config == nil {
		panic("sentry config is nil")
	}
	if config.DSN == "" {
		panic("sentry DSN can not be empty")
	}
	if config.Config == nil {
		config.Config = &render.Config{}
	}
	if config.Config.StdoutPattern == "" {
		config.Config.StdoutPattern = defaultPattern
	}
	if config.Config.OutPattern == "" {
		config.Config.OutPattern = defaultPattern
	}
	if config.Config.OutFile == "" {
		config.Config.OutFile = _infoFile
	}
	if config.Tags == nil {
		config.Tags = make(map[string]string)
	}
	_config = config
	_logger = logger.GetDefaultLogger(_config.Config, patternMap)

	// 创建hub
	err := sentry.Init(sentry.ClientOptions{
		Dsn: config.DSN,
		// TODO: 每个hub的面包屑最大值只能是100
		MaxBreadcrumbs:   MaxBreadcrumbs,
		AttachStacktrace: true,
		Environment:      config.Environment,
		BeforeSend: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
			beforeSend(event, hint)

			// 过滤状态码
			for key, value := range event.Tags {
				if key == TagErrorCode && slice.StrSliceContains(config.ErrCodeFilter, value) {
					return nil
				}
			}

			// 日志打印
			log(event)

			return event
		},
	})
	if err != nil {
		panic(err)
	}

	sentry.ConfigureScope(func(scope *sentry.Scope) {
		internalIP, err := net.GetInternalIP()
		if err == nil {
			config.Tags[TagInternalIP] = internalIP
		}

		for key, value := range config.Tags {
			scope.SetTag(key, value)
		}
	})
}

// 关闭sentry
func Close() {
	_logger.Close()
	sentry.Flush(DefaultFlushTimeout)
	Reset()
}

// 判断sentry是否init
func IsInit() bool {
	return sentry.CurrentHub().Client() != nil
}

// Reset 重置
func Reset() {
	sentry.CurrentHub().BindClient(nil)
}

// 修改issue类型,聚合方式,添加标签和额外信息
func beforeSend(event *sentry.Event, hint *sentry.EventHint) {
	var hintErr error
	if hint.OriginalException != nil {
		hintErr = hint.OriginalException
	} else if hint.RecoveredException != nil {
		re, ok := hint.RecoveredException.(error)
		if ok {
			hintErr = re
		} else {
			event.Extra[ExtraErrorMsg] = hint.RecoveredException
			return
		}
	} else {
		return
	}

	var c errcode.Codes
	if !errors.As(hintErr, &c) {
		c = errcode.Cause(hintErr)
	}
	// 修改issue类型
	if len(event.Exception) != 0 {
		event.Exception[len(event.Exception)-1].Type = c.Error()
	}
	// 自定义聚合方式
	event.Fingerprint = []string{strconv.Itoa(c.Code()), c.Message()}
	// 打标签，加额外信息
	event.Tags[TagErrorCode] = strconv.Itoa(c.Code())
	event.Extra[ExtraErrorMsg] = c.Message()
}
