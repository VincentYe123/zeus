package null

import (
	"encoding/json"
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
)

var (
	nullIntJSON        = []byte(`{"Int":12345,"Valid":true}`)
	nullIntInvalidJSON = []byte(`{"Int":"12345","Valid":true}`)

	nullIntBSON, _ = bson.Marshal(bsonInt(IntFrom(12345)))
)

func TestIntFrom(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := IntFrom(12345)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, 12345, i.Int)
	})

	t.Run("zero", func(t *testing.T) {
		i := IntFrom(0)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, 0, i.Int)
	})

	t.Run("scan valid", func(t *testing.T) {
		var i Int
		err := i.Scan(12345)
		assert.NoError(t, err)
		assert.Equal(t, 12345, i.Int)
		assert.Equal(t, true, i.Valid)
	})

	t.Run("scan nil", func(t *testing.T) {
		var i Int
		err := i.Scan(nil)
		assert.NoError(t, err)
		assert.Equal(t, 0, i.Int)
		assert.Equal(t, false, i.Valid)
	})

	t.Run("scan invalid", func(t *testing.T) {
		var i Int
		err := i.Scan(1.2345)
		assert.Error(t, err)
		assert.Equal(t, 0, i.Int)
		assert.Equal(t, false, i.Valid)
	})

	t.Run("value", func(t *testing.T) {
		i := IntFrom(12345)
		v, err := i.Value()
		assert.NoError(t, err)
		assert.Equal(t, int64(12345), v.(int64))
	})

	t.Run("invalid value", func(t *testing.T) {
		i := NewInt(0, false)
		v, err := i.Value()
		assert.NoError(t, err)
		assert.Nil(t, v)
	})
}

func TestIntFromPtr(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		n := 12345
		i := IntFromPtr(&n)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, 12345, i.Int)
	})

	t.Run("nil", func(t *testing.T) {
		i := IntFromPtr(nil)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, 0, i.Int)
	})
}

func TestInt_UnmarshalJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var i Int
		err := i.UnmarshalJSON(intJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, 12345, i.Int)
	})

	t.Run("string", func(t *testing.T) {
		var i Int
		err := i.UnmarshalJSON(intStringJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, 12345, i.Int)
	})

	t.Run("struct", func(t *testing.T) {
		var i Int
		err := i.UnmarshalJSON(nullIntJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, 12345, i.Int)
	})

	t.Run("invalid struct", func(t *testing.T) {
		var i Int
		err := i.UnmarshalJSON(nullIntInvalidJSON)
		assert.Error(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, 0, i.Int)
	})

	t.Run("null", func(t *testing.T) {
		var i Int
		err := i.UnmarshalJSON(nullJSON)
		assert.NoError(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, 0, i.Int)
	})

	t.Run("blank", func(t *testing.T) {
		var i Int
		err := i.UnmarshalJSON(blankJSON)
		assert.NoError(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, 0, i.Int)
	})

	t.Run("bool", func(t *testing.T) {
		var i Int
		err := i.UnmarshalJSON(boolJSON)
		assert.Error(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, 0, i.Int)
	})

	t.Run("float", func(t *testing.T) {
		var i Int
		err := i.UnmarshalJSON(floatJSON)
		assert.Error(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, 0, i.Int)
	})

	t.Run("overflow", func(t *testing.T) {
		int64Overflow := uint64(math.MaxInt64)

		var i Int
		err := i.UnmarshalJSON([]byte(strconv.FormatUint(int64Overflow, 10)))
		assert.NoError(t, err)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, 9223372036854775807, i.Int)

		int64Overflow++
		err = i.UnmarshalJSON([]byte(strconv.FormatUint(int64Overflow, 10)))
		assert.Error(t, err)
		assert.Equal(t, false, i.Valid)
	})

	t.Run("invalid", func(t *testing.T) {
		var i Int
		err := i.UnmarshalJSON(invalidJSON)
		assert.Error(t, err)
		_, ok := err.(*json.SyntaxError)
		assert.Equal(t, true, ok)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, 0, i.Int)
	})
}

func TestInt_UnmarshalText(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var i Int
		err := i.UnmarshalText([]byte("12345"))
		assert.NoError(t, err)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, 12345, i.Int)
	})

	t.Run("empty", func(t *testing.T) {
		var i Int
		err := i.UnmarshalText([]byte(""))
		assert.NoError(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, 0, i.Int)
	})

	t.Run("nil", func(t *testing.T) {
		var i Int
		err := i.UnmarshalText([]byte(NilString))
		assert.NoError(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, 0, i.Int)
	})
}

func TestInt_MarshalJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := IntFrom(12345)
		data, err := i.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, "12345", string(data))
	})

	t.Run("invalid", func(t *testing.T) {
		i := NewInt(0, false)
		data, err := i.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, NilString, string(data))
	})
}

func TestInt_MarshalText(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := IntFrom(12345)
		data, err := i.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, "12345", string(data))
	})

	t.Run("invalid", func(t *testing.T) {
		i := NewInt(0, false)
		data, err := i.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, "", string(data))
	})
}

func TestInt_Ptr(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := IntFrom(12345)
		ptr := i.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, 12345, *ptr)
	})

	t.Run("false", func(t *testing.T) {
		i := NewInt(0, false)
		ptr := i.Ptr()
		assert.Nil(t, ptr)
	})
}

func TestInt_IsZero(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := IntFrom(12345)
		assert.Equal(t, false, i.IsZero())
	})

	t.Run("empty", func(t *testing.T) {
		i := NewInt(0, true)
		assert.Equal(t, false, i.IsZero())
	})

	t.Run("invalid", func(t *testing.T) {
		i := NewInt(0, false)
		assert.Equal(t, true, i.IsZero())
	})
}

func TestInt_SetValid(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := NewInt(0, false)
		assert.Equal(t, 0, i.Int)
		assert.Equal(t, false, i.Valid)

		i.SetValid(1)
		assert.Equal(t, 1, i.Int)
		assert.Equal(t, true, i.Valid)
	})
}

func TestInt_ValueOrZero(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := NewInt(12345, true)
		assert.Equal(t, 12345, i.ValueOrZero())
	})

	t.Run("invalid", func(t *testing.T) {
		i := NewInt(12345, false)
		assert.Equal(t, 0, i.ValueOrZero())
	})
}

func TestInt_ValueOrDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := NewInt(12345, true)
		assert.Equal(t, 12345, i.ValueOrDefault(0))
	})

	t.Run("invalid", func(t *testing.T) {
		i := NewInt(0, false)
		assert.Equal(t, 12345, i.ValueOrDefault(12345))
	})
}

func TestInt_SetDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := NewInt(12345, true)
		i.SetDefault(0)
		assert.Equal(t, 12345, i.Int)
		assert.Equal(t, true, i.Valid)
	})

	t.Run("invalid", func(t *testing.T) {
		i := NewInt(0, false)
		i.SetDefault(12345)
		assert.Equal(t, 12345, i.Int)
		assert.Equal(t, true, i.Valid)
	})
}

func TestInt_MarshalBSONValue(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := IntFrom(12345)
		tp, data, err := s.MarshalBSONValue()
		assert.NoError(t, err)
		assert.Equal(t, bsontype.Int64, tp)
		assert.Equal(t, int64BSON, data)
	})

	t.Run("invalid", func(t *testing.T) {
		s := NewInt(0, false)
		tp, data, err := s.MarshalBSONValue()
		assert.NoError(t, err)
		assert.Equal(t, bsontype.Null, tp)
		assert.Equal(t, []byte{}, data)
	})
}

func TestInt_UnmarshalBSONValue(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var v Int
		err := v.UnmarshalBSONValue(bsontype.Int64, int64BSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, 12345, v.Int)
	})

	t.Run("int32", func(t *testing.T) {
		var v Int
		err := v.UnmarshalBSONValue(bsontype.Int32, int32BSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, 12345, v.Int)
	})

	t.Run("struct", func(t *testing.T) {
		var v Int
		err := v.UnmarshalBSONValue(bsontype.EmbeddedDocument, nullIntBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, 12345, v.Int)
	})

	t.Run("invalid type", func(t *testing.T) {
		var v Int
		err := v.UnmarshalBSONValue(bsontype.Undefined, int64BSON)
		assert.Error(t, err)
		assert.Equal(t, false, v.Valid)
		assert.Equal(t, 0, v.Int)
	})

	t.Run("invalid data", func(t *testing.T) {
		var v Int
		err := v.UnmarshalBSONValue(bsontype.Int64, []byte{})
		assert.Error(t, err)
		_, ok := err.(bsoncore.InsufficientBytesError)
		assert.Equal(t, true, ok)
		assert.Equal(t, false, v.Valid)
		assert.Equal(t, 0, v.Int)
	})

	t.Run("null", func(t *testing.T) {
		var s Int
		err := s.UnmarshalBSONValue(bsontype.Null, []byte{})
		assert.NoError(t, err)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, 0, s.Int)
	})

	t.Run("string", func(t *testing.T) {
		var v Int
		err := v.UnmarshalBSONValue(bsontype.String, intStringBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, 12345, v.Int)
	})
}
