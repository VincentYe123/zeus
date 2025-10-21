package gin

// GetGinRelativePath 获取gin抽象路由
func GetGinRelativePath(c *Context) string {
	path := c.FullPath()
	if path == "" {
		return "unknown"
	}
	return path
}
