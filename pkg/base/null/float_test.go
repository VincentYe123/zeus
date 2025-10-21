package null

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
)

var (
	floatJSON       = []byte(`1.2345`)
	floatStringJSON = []byte(`"1.2345"`)
	nullFloatJSON   = []byte(`{"Float64":1.2345,"Valid":true}`)

	floatBSON        = bsoncore.AppendDouble(nil, 1.2345)
	floatStringBSON  = bsoncore.AppendString(nil, "1.2345")
	nullFloatBSON, _ = bson.Marshal(bsonFloat(FloatFrom(1.2345)))
)

func TestFloatFrom(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		f := FloatFrom(1.2345)
		assert.Equal(t, true, f.Valid)
		assert.Equal(t, 1.2345, f.Float64)
	})

	t.Run("zero", func(t *testing.T) {
		f := FloatFrom(0)
		assert.Equal(t, true, f.Valid)
		assert.Equal(t, 0.0, f.Float64)
	})

	t.Run("scan valid", func(t *testing.T) {
		var f Float
		err := f.Scan(1.2345)
		assert.NoError(t, err)
		assert.Equal(t, 1.2345, f.Float64)
		assert.Equal(t, true, f.Valid)
	})

	t.Run("scan string", func(t *testing.T) {
		var f Float
		err := f.Scan("1.2345")
		assert.NoError(t, err)
		assert.Equal(t, 1.2345, f.Float64)
		assert.Equal(t, true, f.Valid)
	})

	t.Run("scan nil", func(t *testing.T) {
		var f Float
		err := f.Scan(nil)
		assert.NoError(t, err)
		assert.Equal(t, 0.0, f.Float64)
		assert.Equal(t, false, f.Valid)
	})
}

func TestFloatFromPtr(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		n := 1.2345
		f := FloatFromPtr(&n)
		assert.Equal(t, true, f.Valid)
		assert.Equal(t, 1.2345, f.Float64)
	})

	t.Run("nil", func(t *testing.T) {
		f := FloatFromPtr(nil)
		assert.Equal(t, false, f.Valid)
		assert.Equal(t, 0.0, f.Float64)
	})
}

func TestFloat_UnmarshalJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var f Float
		err := f.UnmarshalJSON(floatJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, f.Valid)
		assert.Equal(t, 1.2345, f.Float64)
	})

	t.Run("string", func(t *testing.T) {
		var f Float
		err := f.UnmarshalJSON(floatStringJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, f.Valid)
		assert.Equal(t, 1.2345, f.Float64)
	})

	t.Run("struct", func(t *testing.T) {
		var f Float
		err := f.UnmarshalJSON(nullFloatJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, f.Valid)
		assert.Equal(t, 1.2345, f.Float64)
	})

	t.Run("null", func(t *testing.T) {
		var f Float
		err := f.UnmarshalJSON(nullJSON)
		assert.NoError(t, err)
		assert.Equal(t, false, f.Valid)
		assert.Equal(t, 0.0, f.Float64)
	})

	t.Run("blank", func(t *testing.T) {
		var f Float
		err := f.UnmarshalJSON(blankJSON)
		assert.NoError(t, err)
		assert.Equal(t, false, f.Valid)
		assert.Equal(t, 0.0, f.Float64)
	})

	t.Run("bool", func(t *testing.T) {
		var f Float
		err := f.UnmarshalJSON(boolJSON)
		assert.Error(t, err)
		assert.Equal(t, false, f.Valid)
		assert.Equal(t, 0.0, f.Float64)
	})

	t.Run("invalid", func(t *testing.T) {
		var f Float
		err := f.UnmarshalJSON(invalidJSON)
		assert.Error(t, err)
		_, ok := err.(*json.SyntaxError)
		assert.Equal(t, true, ok)
		assert.Equal(t, false, f.Valid)
		assert.Equal(t, 0.0, f.Float64)
	})
}

func TestFloat_UnmarshalText(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var f Float
		err := f.UnmarshalText([]byte("1.2345"))
		assert.NoError(t, err)
		assert.Equal(t, true, f.Valid)
		assert.Equal(t, 1.2345, f.Float64)
	})

	t.Run("empty", func(t *testing.T) {
		var f Float
		err := f.UnmarshalText([]byte(""))
		assert.NoError(t, err)
		assert.Equal(t, false, f.Valid)
		assert.Equal(t, 0.0, f.Float64)
	})

	t.Run("nil", func(t *testing.T) {
		var f Float
		err := f.UnmarshalText([]byte(NilString))
		assert.NoError(t, err)
		assert.Equal(t, false, f.Valid)
		assert.Equal(t, 0.0, f.Float64)
	})
}

func TestFloat_MarshalJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		f := FloatFrom(1.2345)
		data, err := f.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, "1.2345", string(data))
	})

	t.Run("invalid", func(t *testing.T) {
		f := NewFloat(0, false)
		data, err := f.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, NilString, string(data))
	})

	t.Run("nan", func(t *testing.T) {
		f := NewFloat(math.NaN(), true)
		_, err := f.MarshalJSON()
		assert.Error(t, err)
	})

	t.Run("inf", func(t *testing.T) {
		f := NewFloat(math.Inf(1), true)
		_, err := f.MarshalJSON()
		assert.Error(t, err)
	})
}

func TestFloat_MarshalText(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		f := FloatFrom(1.2345)
		data, err := f.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, "1.2345", string(data))
	})

	t.Run("invalid", func(t *testing.T) {
		f := NewFloat(0, false)
		data, err := f.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, "", string(data))
	})
}

func TestFloat_Ptr(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		f := FloatFrom(1.2345)
		ptr := f.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, 1.2345, *ptr)
	})

	t.Run("false", func(t *testing.T) {
		f := NewFloat(0, false)
		ptr := f.Ptr()
		assert.Nil(t, ptr)
	})
}

func TestFloat_IsZero(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		f := FloatFrom(1.2345)
		assert.Equal(t, false, f.IsZero())
	})

	t.Run("empty", func(t *testing.T) {
		f := NewFloat(0, true)
		assert.Equal(t, false, f.IsZero())
	})

	t.Run("invalid", func(t *testing.T) {
		f := NewFloat(0, false)
		assert.Equal(t, true, f.IsZero())
	})
}

func TestFloat_SetValid(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		f := NewFloat(0, false)
		assert.Equal(t, 0.0, f.Float64)
		assert.Equal(t, false, f.Valid)

		f.SetValid(1.2345)
		assert.Equal(t, 1.2345, f.Float64)
		assert.Equal(t, true, f.Valid)
	})
}

func TestFloat_ValueOrZero(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		f := NewFloat(1.2345, true)
		assert.Equal(t, 1.2345, f.ValueOrZero())
	})

	t.Run("invalid", func(t *testing.T) {
		f := NewFloat(1.2345, false)
		assert.Equal(t, 0.0, f.ValueOrZero())
	})
}

func TestFloat_ValueOrDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		f := NewFloat(1.2345, true)
		assert.Equal(t, 1.2345, f.ValueOrDefault(0.0))
	})

	t.Run("invalid", func(t *testing.T) {
		f := NewFloat(0.0, false)
		assert.Equal(t, 1.2345, f.ValueOrDefault(1.2345))
	})
}

func TestFloat_SetDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		f := NewFloat(1.2345, true)
		f.SetDefault(0.0)
		assert.Equal(t, 1.2345, f.Float64)
		assert.Equal(t, true, f.Valid)
	})

	t.Run("invalid", func(t *testing.T) {
		f := NewFloat(0.0, false)
		f.SetDefault(1.2345)
		assert.Equal(t, 1.2345, f.Float64)
		assert.Equal(t, true, f.Valid)
	})
}

func TestFloat_MarshalBSONValue(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := FloatFrom(1.2345)
		tp, data, err := s.MarshalBSONValue()
		assert.NoError(t, err)
		assert.Equal(t, bsontype.Double, tp)
		assert.Equal(t, floatBSON, data)
	})

	t.Run("invalid", func(t *testing.T) {
		s := NewFloat(0, false)
		tp, data, err := s.MarshalBSONValue()
		assert.NoError(t, err)
		assert.Equal(t, bsontype.Null, tp)
		assert.Equal(t, []byte{}, data)
	})
}

func TestFloat_UnmarshalBSONValue(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var v Float
		err := v.UnmarshalBSONValue(bsontype.Double, floatBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, 1.2345, v.Float64)
	})

	t.Run("struct", func(t *testing.T) {
		var v Float
		err := v.UnmarshalBSONValue(bsontype.EmbeddedDocument, nullFloatBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, 1.2345, v.Float64)
	})

	t.Run("invalid type", func(t *testing.T) {
		var v Float
		err := v.UnmarshalBSONValue(bsontype.Undefined, floatBSON)
		assert.Error(t, err)
		assert.Equal(t, false, v.Valid)
		assert.Equal(t, float64(0), v.Float64)
	})

	t.Run("invalid data", func(t *testing.T) {
		var v Float
		err := v.UnmarshalBSONValue(bsontype.Double, []byte{})
		assert.Error(t, err)
		_, ok := err.(bsoncore.InsufficientBytesError)
		assert.Equal(t, true, ok)
		assert.Equal(t, false, v.Valid)
		assert.Equal(t, float64(0), v.Float64)
	})

	t.Run("null", func(t *testing.T) {
		var s Float
		err := s.UnmarshalBSONValue(bsontype.Null, []byte{})
		assert.NoError(t, err)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, float64(0), s.Float64)
	})

	t.Run("string", func(t *testing.T) {
		var v Float
		err := v.UnmarshalBSONValue(bsontype.String, floatStringBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, 1.2345, v.Float64)
	})
}
