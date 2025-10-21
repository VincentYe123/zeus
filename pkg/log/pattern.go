package log

import (
	"fmt"
	"strings"
	"sync"

	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

const defaultPattern = "%J{tTLUSm}"

var patternMap = render.MergePatternMaps(map[string]render.PatternFunc{
	"L": patternLevel,
	"M": textMessage,
	"m": jsonMessage,
}, render.CommonPatternMap)

// 是否是内部键，内部键不打印到消息主体中
func isInternalKey(k string) bool {
	switch k {
	case _level, _levelValue, _time, _source, _appID, _uuid:
		return true
	}
	return false
}

func patternLevel(args render.PatternArgs) render.PatternResult {
	return render.NewPatternResult("level", args.GetOrDefault(_level, ""))
}

// 消息主体,用于json形式
func jsonMessage(args render.PatternArgs) render.PatternResult {
	var m string
	msgMap := make(map[string]interface{})

	for k, v := range args {
		if k == _log {
			m = fmt.Sprint(v)
			continue
		}

		// 添加非内部键值对
		if isInternalKey(k) {
			continue
		}
		msgMap[k] = v
	}

	if m != "" {
		// 追加消息主体
		msgMap["log"] = m
	}

	return render.NewPatternResult("message", msgMap)
}

// 消息切片对象池
var messageSlicePool = sync.Pool{
	New: func() interface{} {
		return new([]string)
	},
}

// 消息主体,用于text形式
func textMessage(args render.PatternArgs) render.PatternResult {
	var m string
	s := messageSlicePool.Get().(*[]string)

	for k, v := range args {
		if k == _log {
			m = fmt.Sprint(v)
			continue
		}

		// 添加非内部键值对
		if isInternalKey(k) {
			continue
		}
		*s = append(*s, fmt.Sprintf("%s=%v", k, v))
	}
	// 追加消息主体
	msg := strings.Join(append(*s, m), " ")

	// reset 对象池
	*s = (*s)[:0]
	messageSlicePool.Put(s)

	return render.NewPatternResult("message", msg)
}
