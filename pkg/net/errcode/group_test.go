package errcode

import (
	"testing"

	pkgErrors "github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
)

func TestNewGroup(t *testing.T) {
	t.Run("codes", func(t *testing.T) {
		group := NewGroup(InvalidParams).
			AddChildren(
				pkgErrors.Wrap(MysqlError, "user id:1 not found"),
				pkgErrors.Wrap(MongoError, "user id:2 not found"),
			)

		_, ok := interface{}(group).(Codes)
		assert.Equal(t, true, ok)
	})

	t.Run("wrap", func(t *testing.T) {
		group := NewGroup(InvalidParams).
			AddChildren(
				pkgErrors.Wrap(MysqlError, "user id:1 not found"),
				pkgErrors.Wrap(MongoError, "user id:2 not found"),
			)

		err := pkgErrors.Wrap(group, "this is a test")
		assert.Equal(t, 2, len(group.Children()))
		assert.Equal(t, "this is a test: 1040402:参数错误", err.Error())
	})
}
