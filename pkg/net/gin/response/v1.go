package response

import (
	"context"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/log"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
)

// V1Response 基础响应
type V1Response struct {
	// 错误码
	Code int `json:"errcode"`
	// 错误信息
	Message string `json:"errmsg"`
	// 错误详情
	Detail interface{} `json:"errdetail,omitempty"`
	// 数据
	Data interface{} `json:"data,omitempty"`
}

func (r *V1Response) WithErrCode(code errcode.Codes) ErrCodeResponse {
	var detail interface{}
	if code.Code() != errcode.OK.Code() {
		detail = code.Details()
	}
	return &V1Response{
		Code:    code.FrontendCode(),
		Message: code.Message(),
		Detail:  detail,
		Data:    r.Data,
	}
}

func (r *V1Response) PrintError(ctx context.Context, err error) {
	log.Errorv(ctx, errcode.GetErrorMessageMap(err))
}

func (r *V1Response) GetStatusCode(code errcode.Codes) int {
	return code.StatusCode()
}

// V1PaginationResponse 分页响应
type V1PaginationResponse struct {
	// 总数
	Total int `json:"total"`
	// 页码
	// 从1开始
	Page int `json:"page"`
	// 每页数量
	PageSize int `json:"pagesize"`
	// 数据
	Items interface{} `json:"items"`
}
