package errcode

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	pkgErrors "github.com/pkg/errors"
)

// register codes.
var _codes = map[int]ErrCode{}

// New 新建业务错误码
// 业务错误码必须大于等于2000000
func New(e int, msg string) ErrCode {
	if e < 2000000 {
		panic("business ecode must greater than zero")
	}
	return add(e, msg)
}

// FromStatusCode 从Restful状态码中获取错误码
func FromStatusCode(statusCode int) ErrCode {
	errMsg := http.StatusText(statusCode)
	if errMsg == "" {
		panic(fmt.Sprintf("status code: %d not exist", statusCode))
	}

	errCode := 1000000 + (statusCode/100)*10000 + statusCode

	return add(errCode, errMsg).WithStatusCode(statusCode)
}

// 添加错误码
func add(errCode int, errMsg string) ErrCode {
	if _, ok := _codes[errCode]; ok {
		panic(fmt.Sprintf("ecode: %d already exist", errCode))
	}
	e := newErrCode(errCode, errMsg)
	_codes[errCode] = e
	return e
}

// ErrCode 错误码
type ErrCode struct {
	// 状态码
	statusCode int
	// 基础错误码，要求唯一
	code int
	// 返回给前端的错误码
	frontendCode int
	// 错误信息
	message string
	// 额外详情
	details []interface{}
}

func newErrCode(errCode int, errMsg string) ErrCode {
	return ErrCode{
		statusCode:   http.StatusInternalServerError,
		code:         errCode,
		frontendCode: errCode,
		message:      errMsg,
	}
}

func (e ErrCode) Clone() ErrCode {
	return ErrCode{
		code:         e.code,
		frontendCode: e.frontendCode,
		statusCode:   e.statusCode,
		message:      e.message,
		details:      e.details,
	}
}

func (e ErrCode) Error() string {
	return fmt.Sprintf("%d:%s", e.code, e.message)
}

func (e ErrCode) Code() int { return e.code }

func (e ErrCode) Message() string {
	return e.message
}

func (e ErrCode) FrontendCode() int {
	return e.frontendCode
}

func (e ErrCode) Details() []interface{} {
	if len(e.details) == 0 {
		return []interface{}{e.Error()}
	}

	details := make([]interface{}, len(e.details))
	for i, cur := range e.details {
		details[i] = cur
	}
	return details
}

func (e ErrCode) StatusCode() int {
	if e.statusCode == 0 {
		return http.StatusOK
	}
	return e.statusCode
}

// 设置前端错误码
func (e ErrCode) WithFrontCode(frontendCode int) ErrCode {
	c := e.Clone()
	c.frontendCode = frontendCode
	return c
}

// 设置错误信息
func (e ErrCode) WithMessage(message string) ErrCode {
	c := e.Clone()
	c.message = message
	return c
}

// 设置状态码
func (e ErrCode) WithStatusCode(code int) ErrCode {
	c := e.Clone()
	c.statusCode = code
	return c
}

// WithDetails 设置额外详情
func (e ErrCode) WithDetails(details ...interface{}) ErrCode {
	c := e.Clone()
	c.details = details
	return c
}

// Is 用于`errors.Is`方法
func (e ErrCode) Is(target error) bool {
	return EqualError(e, target)
}

// As 用于`errors.As`方法
func (e ErrCode) As(target interface{}) bool {
	switch x := target.(type) {
	case *ErrCode:
		*x = e
	case **ErrCode:
		*x = &e
	default:
		return false
	}
	return true
}

// Unwrap 用于`errors.Unwrap`方法
func (e ErrCode) Unwrap() error {
	return pkgErrors.New(e.Error())
}

// IsCommonErrCode 判断是否是公共错误码
func IsCommonErrCode(code int) bool {
	return code < MinBusinessErrCode
}

// GetOrNewErrCode 通过code及message获取错误码
// 若存在，则返回
// 若不存在，则新建
func GetOrNewErrCode(code int, msg string) ErrCode {
	if c, ok := _codes[code]; ok {
		return c
	}
	return newErrCode(code, msg)
}

// String 从错误字符串中解析错误码
func String(e string) ErrCode {
	if e == "" {
		return OK
	}

	data := strings.Split(e, ":")
	if len(data) == 0 {
		return InternalError
	}

	code, err := strconv.Atoi(data[0])
	if err != nil {
		return InternalError
	}

	if _, ok := _codes[code]; !ok {
		return InternalError
	}

	return _codes[code]
}
