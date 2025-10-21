package gin

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gitlab.qomolo.com/changqing.ye/zeus/internal"
	_context "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/context"
	_logger "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook/logger"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"
)

const (
	_infoFile  = "ginInfo.log"
	_errorFile = "ginError.log"
	title      = "GIN"

	defaultPattern = "%J{tseUX}"

	defaultRouterPattern = "%J{teMPNl}"

	ZeusHeaderUserIDKey   = "Zeus-User-ID"
	ZeusHeaderDeviceIDKey = "Zeus-Device-ID"

	// LogExtraKey context中额外日志key
	LogExtraKey _context.Key = "LogExtraKey"
)

var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	// 通用支持字符
	"M": method,
	"P": path,
	// 普通日志支持字符
	"X": ginExtra,
	"a": statusCode,
	"L": latency,
	"C": clientIP,
	"r": systemErrorMessage,
	"c": errorCode,
	"m": errorMessage,
	"x": extra,
	"R": relativePath,
	"H": header,
	"B": requestBody,
	// 路由日志支持字符
	"N": handlerName,
	"l": handlerLength,
}, render.CommonPatternMap)

// 获取info级别writer
func GetInfoWriter(conf *Config) io.Writer {
	normalizeConfig(conf)
	conf.OutFile = _infoFile
	logger := _logger.GetDefaultLogger(conf.Config, patternMap)
	return logger
}

// 获取error级别writer
func GetErrorWriter(conf *Config) io.Writer {
	normalizeConfig(conf)
	conf.OutFile = _errorFile
	logger := _logger.GetDefaultLogger(conf.Config, patternMap)
	return logger
}

func normalizeConfig(conf *Config) {
	if conf.Config == nil {
		conf.Config = &render.Config{}
	}
	if conf.OutFile == "" {
		conf.OutFile = _infoFile
	}
	if conf.StdoutRouterPattern == "" {
		conf.StdoutRouterPattern = defaultRouterPattern
	}
	if conf.OutRouterPattern == "" {
		conf.OutRouterPattern = defaultRouterPattern
	}
	if conf.StdoutPattern == "" {
		conf.StdoutPattern = defaultPattern
	}
	if conf.OutPattern == "" {
		conf.OutPattern = defaultPattern
	}
}

// GetDefaultFormatter 获取默认格式化渲染器
func GetDefaultFormatter(conf *Config) HandlerFunc {
	normalizeConfig(conf)

	logger := _logger.GetDefaultLogger(conf.Config, patternMap)

	return func(c *Context) {
		var (
			relativePath = GetGinRelativePath(c)

			request     = c.Request
			header      http.Header
			requestBody string
			urlPath     string
			raw         string

			errCode errcode.Codes = errcode.OK
		)

		if request != nil {
			urlPath = request.URL.Path
			raw = request.URL.RawQuery
			header = request.Header

			if urlPath == "/health" {
				return
			}

			if !conf.RequestBodyOut {
				goto SkipRequest
			}

			bodyBytes, err := io.ReadAll(request.Body)
			if err != nil {
				goto SkipRequest
			}
			err = request.Body.Close()
			if err != nil {
				goto SkipRequest
			}
			request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			requestBody = string(bodyBytes)
		}

	SkipRequest:
		startTime := time.Now()

		c.Next()

		endTime := time.Now()
		if raw != "" {
			urlPath = urlPath + "?" + raw
		}

		if value, ok := c.Get(_context.KeyErrCode); ok {
			if code, ok := value.(errcode.Codes); ok {
				errCode = code
			}
		}

		msg := make(map[string]interface{})
		msg["title"] = title
		msg["end_time"] = endTime
		msg["uuid"] = c.Value(_context.KeyUUID)
		msg["status_code"] = c.Writer.Status()
		msg["latency"] = float64(endTime.Sub(startTime)) / float64(time.Millisecond)
		msg["start_time"] = startTime
		msg["client_ip"] = c.ClientIP()
		msg["method"] = c.Request.Method
		msg["path"] = urlPath
		msg["relative_path"] = relativePath
		msg["sys_error_message"] = c.Errors.ByType(gin.ErrorTypePrivate).String()
		msg["error_message"] = errCode.Message()
		msg["error_code"] = errCode.Code()
		msg["header"] = header
		msg["request_body"] = requestBody
		msg["extra"] = c.Value(LogExtraKey)
		if span, e := internal.GetCurrentSpanFromContext(c.Request.Context()); e == nil {
			msg[render.TraceSpanKey] = span
		}
		logger.Print(msg)
	}
}

func GetDefaultRouterPrintFunc(conf *Config) func(httpMethod, absolutePath, handlerName string, nuHandlers int) {
	normalizeConfig(conf)

	c := *conf.Config
	c.StdoutPattern = conf.StdoutRouterPattern
	c.OutPattern = conf.OutRouterPattern

	logger := _logger.GetDefaultLogger(&c, patternMap)

	return func(httpMethod, absolutePath, handlerName string, nuHandlers int) {
		msg := make(map[string]interface{})
		msg["title"] = title
		msg["end_time"] = time.Now()
		msg["method"] = httpMethod
		msg["path"] = absolutePath
		msg["handler_name"] = handlerName
		msg["handler_length"] = nuHandlers

		logger.Print(msg)
	}
}

// 注入自定义日志
func SetCustomLog(c *Context, v interface{}) {
	c.Set(LogExtraKey, v)
}

// 汇总的gin参数
func ginExtra(args render.PatternArgs) render.PatternResult {
	return render.AggregatePatternFunc("gin", []render.PatternFunc{
		statusCode, latency, clientIP, method,
		path, relativePath, header, requestBody, systemErrorMessage,
		extra, errorCode, errorMessage,
		render.PatternSpanID,
	})(args)
}

// 状态码
func statusCode(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("status_code", args["status_code"])
}

// 请求时间
func latency(args render.PatternArgs) render.PatternResult {
	originValue := args["latency"].(float64)
	duration, err := strconv.ParseFloat(fmt.Sprintf("%.2f", originValue), 64)
	if err != nil {
		duration = originValue
	}
	return render.NewPatternResult("latency", duration)
}

// 客户端ip
func clientIP(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("client_ip", args["client_ip"])
}

// 请求方法
func method(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("method", args["method"])
}

// 请求路径
func path(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("path", args["path"])
}

// 系统错误信息
func systemErrorMessage(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("system_error_message", args["sys_error_message"])
}

// 错误信息
func errorMessage(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("error_message", args["error_message"])
}

// 错误码
func errorCode(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("error_code", args["error_code"])
}

// 自定义参数
func extra(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("extra", args["extra"])
}

// 路由方法
func relativePath(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("relative_path", args["relative_path"])
}

// 请求头
func header(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("header", args["header"])
}

// 请求体
func requestBody(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("request_body", args["request_body"])
}

// 路由处理器名称
func handlerName(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("handler_name", args["handler_name"])
}

// 路由经过的处理器数量
func handlerLength(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("handler_length", args["handler_length"])
}
