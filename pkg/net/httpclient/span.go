package httpclient

import (
	"bytes"
	_context "context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"os"
	"time"

	"github.com/pkg/errors"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ratelimiter"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/runtime"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/log"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/circuitbreaker"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/gin"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/zeus"
)

const (
	CloneKey context.Key = "CloneKey"
	CloneVal string      = "CloneVal"

	RequestServiceHeader string = "Zeus-Service-Name"
)

// defaultTerminateStatusCodes 默认终止重试状态码
var defaultTerminateStatusCodes = []int{http.StatusOK}

type Span struct {
	// 客户端
	client *Client
	// 实际客户端
	originClient http.Client

	// 配置文件
	conf Config
	// 钩子管理器
	manager hook.Manager

	// 错误
	err error
	// 调用源
	source string
	// 请求开始时间
	startTime time.Time
	// 请求结束时间
	endTime time.Time
	// 请求持续时间
	duration time.Duration

	// 降级后的响应
	degradedResponse *http.Response

	// 过滤方法
	filterFunc func(*http.Request, *http.Response) error
	// 通过的状态码数组
	accessStatusCode []int

	// 方法
	method string
	// 请求url
	url string
	// 请求host
	host string
	// 请求endpoint
	endpoint string
	// 请求查询参数
	queryParams *URLValue
	// 请求头
	headers *Header
	// 请求体
	body []byte

	// 当前context
	ctx _context.Context
	// 客户端请求
	Request *http.Request
	// 客户端响应
	Response *http.Response

	// 处理方法数组链
	handlerChain []HandlerFunc
	// 当前处理索引
	handlerIndex int

	// 重试次数
	retry int
	// 终止重试状态码
	terminateStatusCodes []int
	// 限流器
	rateLimiter ratelimiter.RateLimiter
	// 是否由克隆生成
	isCloned bool

	// 文件域名
	fileField string
	// 文件名
	fileName string
	// 文件
	file *os.File
	// 键值对
	fields map[string]string
}

// NewSpan 构建方法
func NewSpan(client *Client) *Span {
	span := &Span{
		conf:             *client.conf,
		manager:          *client.manager,
		accessStatusCode: []int{http.StatusOK},
		handlerIndex:     -1,
		// tracing、metrics、sentry、log通过hook来实现
		handlerChain: []HandlerFunc{
			GetBreakerHandler(), GetFilterHandler(), GetMetricsHandler(),
			GetTracingHandler(), GetSentryHandler(),
		},
		client:       client,
		originClient: *client.client,
	}

	return span
}

func (b *Span) clone() *Span {
	span := &Span{
		conf:             b.conf,
		manager:          b.manager,
		accessStatusCode: b.accessStatusCode,
		handlerIndex:     b.handlerIndex,
		handlerChain:     b.handlerChain,
		client:           b.client,
		originClient:     b.originClient,
		source:           b.source,
		degradedResponse: b.degradedResponse,
		filterFunc:       b.filterFunc,
		method:           b.method,
		url:              b.url,
		host:             b.host,
		endpoint:         b.endpoint,
		queryParams:      b.queryParams,
		body:             b.body,
		ctx:              _context.WithValue(b.ctx, CloneKey, CloneVal),
		Request:          b.Request,
		isCloned:         true,
	}
	if b.headers != nil {
		span.headers = &Header{b.headers.Clone()}
	}

	return span
}

// Next 进行下一个处理
func (b *Span) Next() {
	b.handlerIndex++
	if b.handlerIndex < len(b.handlerChain) {
		b.handlerChain[b.handlerIndex](b)
	}
}

// 实际请求
func (b *Span) fetch() (*http.Response, error) {
	var bodyReader io.Reader
	if b.body != nil && b.file != nil {
		return nil, errors.Wrap(errcode.BadRequest, "Body and UploadFile of httpclient used simultaneously")
	} else if b.body != nil {
		bodyReader = bytes.NewReader(b.body)
	} else if b.file != nil {
		bodyReader = b.blockUploadFile()
	}

	req, err := http.NewRequest(b.method, b.url, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header = b.headers.Header

	req = req.WithContext(
		httptrace.WithClientTrace(
			b.ctx,
			&httptrace.ClientTrace{
				GotConn: func(info httptrace.GotConnInfo) {
					b.endpoint = info.Conn.RemoteAddr().String()
				},
			},
		),
	)
	b.host = req.URL.Host

	b.Request = req
	b.Next()

	return b.Response, b.err
}

// blockUploadFile 分块上传文件
func (b *Span) blockUploadFile() *io.PipeReader {
	pipeR, pipeW := io.Pipe()
	mw := multipart.NewWriter(pipeW)
	b.headers.Set("Content-Type", mw.FormDataContentType())
	go func() {
		var err error
		defer func() {
			if r := recover(); r != nil {
				err = errors.New(fmt.Sprintf("recover from %v", r))
			}
			_ = mw.Close()
			_ = pipeW.Close()
			if err != nil {
				log.Error("upload file %s failed %v", b.fileName, err)
			}
		}()
		// part构建
		part, err := mw.CreateFormFile(b.fileField, b.fileName)
		if err != nil {
			return
		}
		// 文件读入
		_, err = io.Copy(part, b.file)
		if err != nil {
			return
		}
		// 键值对写入
		for k, v := range b.fields {
			if err = mw.WriteField(k, v); err != nil {
				return
			}
		}
	}()
	return pipeR
}

// GetURLBreaker 获取当前url的断路器
func (b *Span) GetURLBreaker(rawURL string) (*circuitbreaker.Breaker, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	breaker := b.client.breakerGroup.Get(parsedURL.Host)
	if breaker != nil {
		return breaker, nil
	}
	breaker = circuitbreaker.NewRateBreaker(b.conf.BreakerRate, int64(b.conf.BreakerMinSample))
	b.client.breakerGroup.Add(parsedURL.Host, breaker)
	return breaker, nil
}

// GetConfig 获取配置
func (b *Span) GetConfig() Config {
	return b.conf
}

// RequestBodyOut 设置是否打印请求body
func (b *Span) RequestBodyOut(requestBodyOut bool) *Span {
	b.conf.RequestBodyOut = requestBodyOut
	return b
}

// ResponseBodyOut 设置是否打印响应body
func (b *Span) ResponseBodyOut(responseBodyOut bool) *Span {
	b.conf.ResponseBodyOut = responseBodyOut
	return b
}

// RequestTimeout 设置请求超时时间
func (b *Span) RequestTimeout(timeout time.Duration) *Span {
	b.originClient.Timeout = timeout
	return b
}

// CheckRedirect 设置重定向函数
func (b *Span) CheckRedirect(f func(req *http.Request, via []*http.Request) error) *Span {
	b.originClient.CheckRedirect = f
	return b
}

// DisableBreaker 设置是否关闭断路器
func (b *Span) DisableBreaker(disableBreaker bool) *Span {
	b.conf.DisableBreaker = disableBreaker
	return b
}

// BreakerRate 设置断路器断路最小错误比例 0~1
func (b *Span) BreakerRate(rate float64) *Span {
	if rate > 1.0 || rate < 0 {
		b.err = errors.New("breaker rate is invalid")
		return b
	}

	b.conf.BreakerRate = rate
	return b
}

// BreakerMinSample 设置断路器断路最小采样数
func (b *Span) BreakerMinSample(minSample int) *Span {
	if minSample < 0 {
		b.err = errors.New("breaker min sample is invalid")
		return b
	}

	b.conf.BreakerMinSample = minSample
	return b
}

// DisableTracing 设置是否关闭链路跟踪
func (b *Span) DisableTracing(disableTracing bool) *Span {
	b.conf.DisableTracing = disableTracing
	return b
}

// DisableSentry 设置是否关闭sentry
func (b *Span) DisableSentry(disableSentry bool) *Span {
	b.conf.DisableSentry = disableSentry
	return b
}

// GetMethod 获取方法
func (b *Span) GetMethod() string {
	return b.method
}

// Method 设置方法
func (b *Span) Method(method string) *Span {
	b.method = method
	return b
}

// GetURL 获取请求url
func (b *Span) GetURL() string {
	return b.url
}

// URL 设置请求url
func (b *Span) URL(requestURL string) *Span {
	b.url = requestURL
	return b
}

// GetQueryParams 获取请求查询参数
func (b *Span) GetQueryParams() *URLValue {
	return b.queryParams
}

// QueryParams 设置请求查询参数
func (b *Span) QueryParams(queryParams *URLValue) *Span {
	b.queryParams = queryParams
	return b
}

// GetHeaders 获取请求头
func (b *Span) GetHeaders() *Header {
	return b.headers
}

// Headers 设置请求头
func (b *Span) Headers(headers *Header) *Span {
	b.headers = headers
	return b
}

// GetBody 获取请求体
func (b *Span) GetBody() []byte {
	return b.body
}

// Body 设置请求体
func (b *Span) Body(body []byte) *Span {
	b.body = body
	return b
}

// GetDuration 获取请求持续时间
func (b *Span) GetDuration() time.Duration {
	return b.duration
}

// GetStartTime 获取请求开始时间
func (b *Span) GetStartTime() time.Time {
	return b.startTime
}

// GetEndTime 获取请求结束时间
func (b *Span) GetEndTime() time.Time {
	return b.endTime
}

// FormBody 设置表单请求体
func (b *Span) FormBody(requestForm *Form) *Span {
	if requestForm == nil {
		return b
	}

	b.body = []byte(requestForm.Encode())
	return b
}

// JSONBody 设置Json请求体
func (b *Span) JSONBody(requestBody interface{}) *Span {
	if requestBody == nil {
		return b
	}

	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		b.err = errors.WithStack(err)
		return b
	}

	b.body = requestJSON
	return b
}

// GetDegradedResponse 获取降级后的响应
func (b *Span) GetDegradedResponse() *http.Response {
	return b.degradedResponse
}

// DegradedResponse 设置降级后的响应
func (b *Span) DegradedResponse(statusCode int, body []byte) *Span {
	b.degradedResponse = &http.Response{
		StatusCode: statusCode,
		Body:       io.NopCloser(bytes.NewReader(body)),
	}
	return b
}

// DegradedJSONResponse 设置降级后的Json响应
func (b *Span) DegradedJSONResponse(body interface{}) *Span {
	requestJSON, err := json.Marshal(body)
	if err != nil {
		b.err = errors.WithStack(err)
		return b
	}

	return b.DegradedResponse(http.StatusOK, requestJSON)
}

// GetFilterFunc 获取过滤方法
func (b *Span) GetFilterFunc() func(*http.Request, *http.Response) error {
	return b.filterFunc
}

// FilterFunc 设置过滤方法
func (b *Span) FilterFunc(filterFunc func(*http.Request, *http.Response) error) *Span {
	b.filterFunc = filterFunc
	return b
}

// EmptyFilterFunc 设置空的过滤方法
func (b *Span) EmptyFilterFunc() *Span {
	b.filterFunc = func(request *http.Request, response *http.Response) error {
		return nil
	}
	return b
}

// GetAccessStatusCode 获取通过的状态码
func (b *Span) GetAccessStatusCode() []int {
	return b.accessStatusCode
}

// AccessStatusCode 设置通过的状态码
func (b *Span) AccessStatusCode(statusCode ...int) *Span {
	b.accessStatusCode = statusCode
	return b
}

// AddHandler 增加处理方法
func (b *Span) AddHandler(handlerFunc HandlerFunc) *Span {
	b.handlerChain = append(b.handlerChain, handlerFunc)
	return b
}

// GetError 获取错误
func (b *Span) GetError() error {
	return b.err
}

// SetError 设置错误
func (b *Span) SetError(err error) *Span {
	if err != nil {
		b.err = err
	}
	return b
}

// GetContext 获取上下文
func (b *Span) GetContext() _context.Context {
	return b.ctx
}

// Fetch 请求
func (b *Span) Fetch(ctx _context.Context) *Response {
	var (
		resp *http.Response
		err  error
	)
	if b.err != nil {
		return NewResponse(nil, b.err)
	}

	b.source = runtime.GetDefaultFilterCallers()
	if b.queryParams != nil && b.queryParams.Values != nil {
		b.url = fmt.Sprintf("%s?%s", b.url, b.queryParams.Encode())
	}

	if b.headers == nil {
		b.headers = GetDefaultHeader()
	}

	if clientIP := context.GetString(ctx, context.KeyClientIP); clientIP != "" {
		b.headers.Add(gin.ZeusPlatform, clientIP)
	}

	if projectName := os.Getenv(zeus.SystemEnvProjectName); projectName != "" {
		appName := os.Getenv(zeus.SystemEnvAppName)
		if appName == "" {
			appName = "unknown"
		}
		b.headers.Add(RequestServiceHeader, fmt.Sprintf("%s-%s", projectName, appName))
	}

	b.ctx = ctx
	b.AddHandler(GetHookHandler())
	b.AddHandler(GetOriginHTTPHandler())

	// 无需重试
	if b.retry == 0 {
		resp, err = b.fetch()
		return NewResponse(resp, err)
	}

	// 重试模式下克隆span，防止数据混淆
	mainClone := b.clone()
	resp, err = mainClone.fetch()
	if b.needRetry(resp, err) {
		success, r, e := b.retryDo()
		if success {
			resp, err = r, e
		}
	}

	return NewResponse(resp, err)
}

func (b *Span) retryDo() (success bool, resp *http.Response, err error) {
	for i := 0; i < b.retry; i++ {
		delay := b.rateLimiter.When(nil)
		<-time.NewTimer(delay).C
		r, e := b.clone().fetch()
		if !b.needRetry(r, e) {
			return true, r, e
		}
	}
	return false, nil, nil
}

// needRetry 判断重试
func (b *Span) needRetry(resp *http.Response, err error) bool {
	// 出错重试 todo: 错误状态细分
	if err != nil {
		return true
	}
	// 属于终止错误码停止重试
	for _, c := range b.terminateStatusCodes {
		if c == resp.StatusCode {
			return false
		}
	}
	return false
}

// Retry 设置重试配置，串行重试，仅支持幂等操作，强制禁止**POST**方法重试，PUT方法重试请咨询服务提供方。
//
// count为重试次数，
//
// rateLimiter限制请求频率，限流器见包pkg/base/rate_limiter
//
// 返回错误码在terminateStatusCodes中将终止重试，默认为http.StatusOK。
func (b *Span) Retry(count int, rateLimiter ratelimiter.RateLimiter, terminateStatusCodes ...int) *Span {
	if b.method == http.MethodPost {
		panic("forbid retry POST")
	}
	b.retry = count
	b.accessStatusCode = append(b.accessStatusCode, terminateStatusCodes...)
	b.terminateStatusCodes = defaultTerminateStatusCodes
	b.terminateStatusCodes = append(b.terminateStatusCodes, terminateStatusCodes...)
	b.rateLimiter = rateLimiter
	return b
}

// UploadFile 用于上传文件，与Body(body []byte)不能同时使用
func (b *Span) UploadFile(fileField, fileName string, file *os.File) *Span {
	b.fileField = fileField
	b.fileName = fileName
	b.file = file
	return b
}

// WriteFields 上传文件附带键值对
func (b *Span) WriteFields(fields map[string]string) *Span {
	b.fields = fields
	return b
}
