package httpclient

import (
	"net/http"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin/response"

	"github.com/pkg/errors"
)

type OptionHandlerFunc func(*Span) *Span

// Option 请求额外参数
type Option struct {
	HandlerFunc OptionHandlerFunc
}

// Apply 导入参数
func (o *Option) Apply(s *Span) *Span {
	return o.HandlerFunc(s)
}

// CustomizedOption 自定义请求参数
func CustomizedOption(f OptionHandlerFunc) *Option {
	return &Option{HandlerFunc: f}
}

// CustomizedDegradeOption 自定义降级响应体
func CustomizedDegradeOption(data interface{}) *Option {
	return &Option{
		HandlerFunc: func(s *Span) *Span {
			return s.AddHandler(func(s *Span) {
				if s.Response == nil || s.Response.StatusCode != http.StatusOK {
					s.SetError(errors.Errorf("response is %v , can't access", s.Response))
				}
			}).
				DegradedJSONResponse(&response.V1Response{
					Code:    0,
					Message: "success",
					Data:    data,
				})
		},
	}
}
