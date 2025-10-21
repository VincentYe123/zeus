package errcode

import (
	"fmt"
	"strings"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/runtime"

	"github.com/pkg/errors"
)

// Codes 错误码接口
type Codes interface {
	// Error 实际错误
	Error() string
	// Code 基础错误码
	Code() int
	// FrontendCode 返回到Restful前端的错误码
	FrontendCode() int
	// Message 错误信息
	Message() string
	// Details 错误详情
	Details() []interface{}
	// StatusCode 状态码
	StatusCode() int
}

// Cause 查询导致错误的错误码
func Cause(e error) Codes {
	if e == nil {
		return OK
	}
	// github.com/pkg/errors
	ec, ok := errors.Cause(e).(Codes)
	if ok {
		if ec == (*ErrCode)(nil) {
			return UnknownError
		}
		return ec
	}

	return String(e.Error())
}

// Equal 判断错误码是否相等
func Equal(a, b Codes) bool {
	if a == nil {
		a = OK
	}
	if b == nil {
		b = OK
	}
	return a.Code() == b.Code()
}

// EqualError 判断错误与错误码是否相等
func EqualError(code Codes, err error) bool {
	return Cause(err).Code() == code.Code()
}

type ErrorDetail struct {
	Line    string `json:"line"`
	Message string `json:"message"`
}

// GetErrorDetails 获取错误详情
func GetErrorDetails(err error) []ErrorDetail {
	detail := make([]ErrorDetail, 0)
	errString := strings.Replace(fmt.Sprintf("%+v", err), "\n\t", " => ", -1)
	for _, item := range strings.Split(errString, "\n") {
		var line, funcName string
		isMatched := false
		detailArray := strings.SplitN(item, " => ", 2)
		if len(detailArray) == 0 {
			continue
		} else if len(detailArray) == 1 {
			line = ""
			funcName = detailArray[0]
		} else {
			for _, re := range runtime.DefaultFilterCaller {
				if strings.Contains(detailArray[1], re) {
					isMatched = true
					break
				}
			}

			funcName = detailArray[0]
			line = detailArray[1]
		}

		if !isMatched {
			detail = append(detail, ErrorDetail{
				Line:    line,
				Message: funcName,
			})
		}
	}
	return detail
}

// GetErrorMessageMap 获取错误信息map
func GetErrorMessageMap(err error) map[string]interface{} {
	detail := GetErrorDetails(err)

	code := Cause(err)

	result := map[string]interface{}{
		"code":       code.Code(),
		"log":        code.Message(),
		"front_code": code.FrontendCode(),
		"detail":     detail,
	}

	return result
}
