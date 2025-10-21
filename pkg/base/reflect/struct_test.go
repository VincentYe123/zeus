package reflect

import (
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
)

type invalidMarshal string

func (m invalidMarshal) MarshalJSON() ([]byte, error) {
	return nil, errors.New("invalid struct")
}

func TestInterfaceToSlice(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := []int{1, 2, 3, 4}
		res, err := InterfaceToSlice(i)
		assert.NoError(t, err)
		assert.Len(t, res, 4)
		assert.Equal(t, 1, res[0])
	})

	t.Run("invalid type", func(t *testing.T) {
		i := 1
		res, err := InterfaceToSlice(i)
		assert.Error(t, err)
		assert.Equal(t, "obj type is not slice", err.Error())
		assert.Nil(t, res)
	})
}

func TestStructToMapByJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		type S struct {
			A string   `json:"a"`
			B int      `json:"b"`
			C bool     `json:"c"`
			D []string `json:"d"`
		}
		s := S{
			A: "string",
			B: 1,
			C: true,
			D: []string{"a", "b", "c"},
		}

		res, err := StructToMapByJSON(s)
		assert.NoError(t, err)
		assert.Equal(t, s.A, res["a"])
		assert.Equal(t, float64(s.B), res["b"])
		assert.Equal(t, s.C, res["c"])
		assert.Equal(t, s.D[0], res["d"].([]interface{})[0])
	})

	t.Run("no tag", func(t *testing.T) {
		type S struct {
			A string
			B int `json:"b"`
		}
		s := S{
			A: "string",
			B: 1,
		}

		res, err := StructToMapByJSON(s)
		assert.NoError(t, err)
		assert.Equal(t, s.A, res["A"])
		assert.Equal(t, float64(s.B), res["b"])
	})

	t.Run("empty", func(t *testing.T) {
		type S struct {
			A string `json:"a"`
			B int    `json:"b"`
		}
		s := S{
			B: 1,
		}

		res, err := StructToMapByJSON(s)
		assert.NoError(t, err)
		_, ok := res["a"]
		assert.Equal(t, true, ok)
		assert.Equal(t, float64(s.B), res["b"])
	})

	t.Run("omitempty", func(t *testing.T) {
		type S struct {
			A string `json:"a,omitempty"`
			B int    `json:"b"`
		}
		s := S{
			B: 1,
		}

		res, err := StructToMapByJSON(s)
		assert.NoError(t, err)
		_, ok := res["a"]
		assert.Equal(t, false, ok)
		assert.Equal(t, float64(s.B), res["b"])
	})

	t.Run("invalid marshal", func(t *testing.T) {
		type S struct {
			A invalidMarshal `json:"a"`
			B int            `json:"b"`
		}
		s := S{
			A: "string",
			B: 1,
		}

		res, err := StructToMapByJSON(s)
		assert.Error(t, err)
		assert.Nil(t, res)
	})
}
