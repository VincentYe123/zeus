package context

type Key string

func (k Key) ToString() string {
	return string(k)
}

func NewKey(s string) Key {
	return Key(s)
}

const (
	// KeyUUID 存放uuid
	KeyUUID Key = "uuid"
	// KeyRequestPath 存放请求路由
	KeyRequestPath Key = "request_path"
	// KeyRequestMethod 存放请求方法
	KeyRequestMethod Key = "request_method"
	// KeyErrCode 存放错误码
	KeyErrCode Key = "err_code"
	// KeyTraceID 存放trace id
	KeyTraceID Key = "context_trace_id"
	// KeyClientIP 存放客户端 IP
	KeyClientIP Key = "context_client_ip"
)
