package deepcopy

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProcessorValue_GetParentStruct(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		type s struct {
			A int
			B string
		}
		dst := s{
			A: 1,
			B: "b",
		}
		v := NewStructFieldProcessorValue(reflect.ValueOf(dst), 0).
			GetParentStruct().
			Interface().(s)
		assert.Equal(t, 1, v.A)
		assert.Equal(t, "b", v.B)
	})

	t.Run("invalid", func(t *testing.T) {
		v := NewDefaultProcessorValue().
			GetParentStruct()
		assert.Equal(t, reflect.Value{}, v)
	})
}

func TestProcessorValue_GetStructField(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		type s struct {
			A int
			B string
		}
		dst := s{
			A: 1,
			B: "b",
		}
		v := NewStructFieldProcessorValue(reflect.ValueOf(dst), 0).
			GetStructField()
		assert.Equal(t, "A", v.Name)
	})

	t.Run("invalid", func(t *testing.T) {
		v := NewDefaultProcessorValue().
			GetStructField()
		assert.Equal(t, reflect.StructField{}, v)
	})
}

func TestProcessorValue_GetStructFieldTag(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		type s struct {
			A int `deepcopy:"some:a"`
			B string
		}
		dst := s{
			A: 1,
			B: "b",
		}
		v, ok := NewStructFieldProcessorValue(reflect.ValueOf(dst), 0).
			GetStructFieldTag("some")
		assert.Equal(t, "a", v)
		assert.Equal(t, true, ok)
	})

	t.Run("invalid", func(t *testing.T) {
		v, ok := NewDefaultProcessorValue().
			GetStructFieldTag("")
		assert.Equal(t, "", v)
		assert.Equal(t, false, ok)
	})
}
