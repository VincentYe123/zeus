package zeus

import "context"

// DaoInterface 数据层接口
type DaoInterface interface {
	// Close 关闭数据层
	Close(c context.Context)
}
