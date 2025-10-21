package response

import (
	"context"
	"errors"

	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/sentry"

	"github.com/gin-gonic/gin/render"
	_errors "github.com/pkg/errors"
)

// ErrCodeResponse 带错误码的响应接口
type ErrCodeResponse interface {
	PrintError(ctx context.Context, err error)

	WithErrCode(code errcode.Codes) ErrCodeResponse

	GetStatusCode(code errcode.Codes) int
}

// InjectJSON 自定义返回json
// 自定义结构体需要实现ErrCodeResponse接口
func InjectJSON(ctx *gin.Context, data ErrCodeResponse, err error) {
	if err != nil {
		sentry.CaptureWithTags(ctx, err)
		data.PrintError(ctx, err)
	}

	// 防止超时请求
	select {
	case <-ctx.Request.Context().Done():
		return
	default:
	}

	// 适配fmt.Errorf及errors.Wrapf方法
	var code errcode.Codes
	if !errors.As(err, &code) {
		code = errcode.Cause(err)
	}
	ctx.Set(_context.KeyErrCode, code)

	statusCode := data.GetStatusCode(code)
	renderData := data.WithErrCode(code)

	if ctx.Writer.Written() {
		return
	}
	ctx.Render(statusCode, render.JSON{
		Data: renderData,
	})
}

// StandardJSON 返回json
func StandardJSON(ctx *gin.Context, data interface{}, err error) {
	InjectJSON(
		ctx,
		&V1Response{
			Data: data,
		},
		err,
	)
}

// StandardInvalidParamsJSON 返回非法请求参数的json
func StandardInvalidParamsJSON(ctx *gin.Context, data interface{}, err error) {
	StandardJSON(ctx, data, _errors.Wrap(errcode.InvalidParams, err.Error()))
}

// StandardPaginationJSON 返回分页的json
func StandardPaginationJSON(ctx *gin.Context, total, page, size int, items interface{}, err error) {
	StandardJSON(ctx, &V1PaginationResponse{
		Total:    total,
		Page:     page,
		PageSize: size,
		Items:    items,
	}, err)
}

// Redirect 重定向请求, errCode用于Prometheus数据上报，使用非errcode.OK将触发报错统计
func Redirect(ctx *gin.Context, code int, location string, err error) {
	var errCode errcode.Codes
	if !errors.As(err, &errCode) {
		errCode = errcode.Cause(err)
	}

	ctx.Set(_context.KeyErrCode, errCode)
	ctx.Redirect(code, location)
}

// Render 自定义响应内容
func Render(ctx *gin.Context, r render.Render, err error) {
	var errCode errcode.Codes
	if !errors.As(err, &errCode) {
		errCode = errcode.Cause(err)
	}

	ctx.Set(_context.KeyErrCode, errCode)
	ctx.Render(errCode.StatusCode(), r)
}
