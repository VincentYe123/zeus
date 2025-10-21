package sentry

import (
	"time"

	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"

	"github.com/getsentry/sentry-go"
	sentrygin "github.com/getsentry/sentry-go/gin"
)

const (
	// gin默认刷新超时时间
	GinDefaultFlushTimeout = time.Second * 2
)

// gin中间件配置
type GinOption struct {
	// 是否捕获
	Recover bool
	// 事件发送的超时时间
	Timeout time.Duration
}

func GinMiddleware(option *GinOption) gin.HandlerFunc {
	if option == nil {
		option = &GinOption{}
	}
	if option.Timeout == 0 {
		option.Timeout = GinDefaultFlushTimeout
	}

	return gin.CustomHandler(
		sentrygin.New(sentrygin.Options{
			Repanic: !option.Recover,
			Timeout: option.Timeout,
		}),
	)
}

func GlobalTagsMiddleware(globalTags map[string]string) gin.HandlerFunc {
	if globalTags == nil {
		globalTags = make(map[string]string)
	}

	return func(ctx *gin.Context) {
		if hub := GetHubFromContext(ctx); hub != nil {
			for k, v := range globalTags {
				hub.Scope().SetTag(k, v)
			}
			// 增加默认tag
			hub.Scope().SetTag(_context.KeyRequestPath.ToString(), _context.GetString(ctx, _context.KeyRequestPath))
			hub.Scope().SetTag(_context.KeyRequestMethod.ToString(), _context.GetString(ctx, _context.KeyRequestMethod))
			// 增加uuid
			hub.Scope().SetExtra(
				string(_context.KeyUUID),
				_context.GetStringOrDefault(ctx, _context.KeyUUID, "unknown"),
			)

			hub.Scope().SetLevel(sentry.LevelFatal)
		}
		ctx.Next()
	}
}
