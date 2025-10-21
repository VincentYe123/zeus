package context

import "context"

// GetString 获取指定key的value
func GetString(ctx context.Context, key Key) string {
	return GetStringOrDefault(ctx, key, "")
}

// GetStringOrDefault 获取指定key的value，没有获取到则返回默认
func GetStringOrDefault(ctx context.Context, key Key, defaultValue string) string {
	v, ok := ctx.Value(key).(string)
	if !ok || v == "" {
		return defaultValue
	}

	return v
}
