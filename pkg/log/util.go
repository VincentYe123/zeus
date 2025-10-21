package log

import (
	"context"

	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
)

// 增加额外参数
func addExtraField(ctx context.Context, fields map[string]interface{}) {
	fields[_appID] = c.AppID
	fields[_uuid] = ctx.Value(_context.KeyUUID)
}
