package runtime

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
)

const (
	// defaultMaxCallersDepth 默认最大callers栈深度
	defaultMaxCallersDepth = 32
	// defaultCallersSkip 默认callers跳过栈数量
	defaultCallersSkip = 4
)

var (
	// DefaultFilterCaller 过滤调用栈的正则数组
	DefaultFilterCaller = []string{
		EsCaller,
		HbaseCaller,
		MongoCaller,
		RedisCaller,
		GormCaller,
		GinCaller,
		SentryCaller,
		ZeusCaller,
	}

	// EsCaller es的调用栈过滤
	EsCaller = `github.com/elastic/go-elasticsearch`
	// HbaseCaller hbase的调用栈过滤
	HbaseCaller = `github.com/tsuna/gohbase`
	// MongoCaller mongo的调用栈过滤
	MongoCaller = `go.mongodb.org/mongo-driver`
	// RedisCaller redis的调用栈过滤
	RedisCaller = `github.com/redis/go-redis`
	// GormCaller gorm的调用栈过滤
	GormCaller = `gorm.io/gorm`
	// GinCaller gin的调用栈过滤
	GinCaller = `github.com/gin-gonic/gin`
	// SentryCaller sentry的调用栈过滤
	SentryCaller = `github.com/getsentry/sentry-go`
	// ZeusCaller zeus的调用栈过滤
	ZeusCaller = `gitlab.qomolo.com/changqing.ye/zeus`
)

// GetCaller 获取调用栈中的单行
func GetCaller(skip int) (name string) {
	if _, file, lineNo, ok := runtime.Caller(skip); ok {
		return file + ":" + strconv.Itoa(lineNo)
	}

	return "unknown:0"
}

// GetFullCallers 获取完整调用栈
func GetFullCallers() []string {
	var pcs [defaultMaxCallersDepth]uintptr
	n := runtime.Callers(0, pcs[:])

	callers := make([]string, 0)
	for _, pc := range pcs[0:n] {
		file := "unknown"
		lineNo := 0
		fn := runtime.FuncForPC(pc - 1)
		if fn != nil {
			file, lineNo = fn.FileLine(pc - 1)
		}

		callers = append(callers, fmt.Sprintf("%s:%d ", file, lineNo))
	}

	debug.PrintStack()
	return callers
}

// GetDefaultFilterCallers 获取过滤后的调用栈
func GetDefaultFilterCallers() string {
	return retrieveFilteredCallers(DefaultFilterCaller)
}

// GetFilterCallers 获取过滤后的调用栈
func GetFilterCallers(filters []string) string {
	return retrieveFilteredCallers(filters)
}

// retrieveFilteredCallers 获取过滤后调用栈
func retrieveFilteredCallers(filters []string) string {
	callers := retrieveCallers()
	var ret []string
	for _, caller := range callers {
		isMatched := false
		for _, re := range filters {
			if strings.Contains(caller, re) {
				isMatched = true
				break
			}
		}

		if !isMatched {
			ret = append(ret, caller)
		}
	}

	return fmt.Sprintf(`[%s]`, strings.Join(ret, ","))
}

// retrieveCallers 获取调用栈信息。
// 由于历史原因，转换为uintptr类型的程序计数器（PC：Program Counter）值需要减1，
// 才能表示调用栈内的实际值。
func retrieveCallers() []string {
	var pcs [defaultMaxCallersDepth]uintptr
	n := runtime.Callers(defaultCallersSkip, pcs[:])
	callers := make([]string, 0)
	for _, pc := range pcs[0:n] {
		fn := runtime.FuncForPC(pc - 1)
		if fn == nil {
			continue
		}

		file, lineNo := fn.FileLine(pc - 1)
		name := funcName(fn.Name())
		callers = append(callers, fmt.Sprintf(`{"message":"%s", "line":"%s:%d"}`, name, file, lineNo))
	}

	return callers
}

// funcName remove path prefix of function name
func funcName(name string) string {
	idx := strings.LastIndex(name, "/")
	return name[idx+1:]
}
