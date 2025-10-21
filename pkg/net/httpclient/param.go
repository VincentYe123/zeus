package httpclient

import "net/url"

// 请求参数
type URLValue struct {
	url.Values
}

// 新建请求参数
func NewURLValue() *URLValue {
	v := url.Values{}

	return &URLValue{
		Values: v,
	}
}

// 添加请求参数
func (v *URLValue) Add(key, value string) *URLValue {
	v.Values.Add(key, value)
	return v
}
