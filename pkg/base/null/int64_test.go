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
	intJSON       = []byte(`12345`)
	intStringJSON = []byte(`"12345"`)
	nullInt64JSON = []byte(`{"Int64":12345,"Valid":true}`)

	int64BSON        = bsoncore.AppendInt64(nil, 12345)
	int32BSON        = bsoncore.AppendInt32(nil, 12345)
	intStringBSON    = bsoncore.AppendString(nil, "12345")
	nullInt64BSON, _ = bson.Marshal(bsonInt64(Int64From(12345)))
)

func TestInt64From(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := Int64From(int64(12345))
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, int64(12345), i.Int64)
	})

	t.Run("zero", func(t *testing.T) {
		i := Int64From(int64(0))
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, int64(0), i.Int64)
	})

	t.Run("scan valid", func(t *testing.T) {
		var i Int64
		err := i.Scan(int64(12345))
		assert.NoError(t, err)
		assert.Equal(t, int64(12345), i.Int64)
		assert.Equal(t, true, i.Valid)
	})

	t.Run("scan nil", func(t *testing.T) {
		var i Int64
		err := i.Scan(nil)
		assert.NoError(t, err)
		assert.Equal(t, int64(0), i.Int64)
		assert.Equal(t, false, i.Valid)
	})

	t.Run("scan invalid", func(t *testing.T) {
		var i Int64
		err := i.Scan(1.2345)
		assert.Error(t, err)
		assert.Equal(t, int64(0), i.Int64)
		assert.Equal(t, true, i.Valid)
	})
}

func TestInt64FromPtr(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		n := int64(12345)
		i := Int64FromPtr(&n)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, int64(12345), i.Int64)
	})

	t.Run("nil", func(t *testing.T) {
		i := Int64FromPtr(nil)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, int64(0), i.Int64)
	})
}

func TestInt64_UnmarshalJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var i Int64
		err := i.UnmarshalJSON(intJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, int64(12345), i.Int64)
	})

	t.Run("string", func(t *testing.T) {
		var i Int64
		err := i.UnmarshalJSON(intStringJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, int64(12345), i.Int64)
	})

	t.Run("struct", func(t *testing.T) {
		var i Int64
		err := i.UnmarshalJSON(nullInt64JSON)
		assert.NoError(t, err)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, int64(12345), i.Int64)
	})

	t.Run("null", func(t *testing.T) {
		var i Int64
		err := i.UnmarshalJSON(nullJSON)
		assert.NoError(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, int64(0), i.Int64)
	})

	t.Run("blank", func(t *testing.T) {
		var i Int64
		err := i.UnmarshalJSON(blankJSON)
		assert.NoError(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, int64(0), i.Int64)
	})

	t.Run("bool", func(t *testing.T) {
		var i Int64
		err := i.UnmarshalJSON(boolJSON)
		assert.Error(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, int64(0), i.Int64)
	})

	t.Run("float", func(t *testing.T) {
		var i Int64
		err := i.UnmarshalJSON(floatJSON)
		assert.Error(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, int64(0), i.Int64)
	})

	t.Run("overflow", func(t *testing.T) {
		int64Overflow := uint64(math.MaxInt64)

		var i Int64
		err := i.UnmarshalJSON([]byte(strconv.FormatUint(int64Overflow, 10)))
		assert.NoError(t, err)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, int64(9223372036854775807), i.Int64)

		int64Overflow++
		err = i.UnmarshalJSON([]byte(strconv.FormatUint(int64Overflow, 10)))
		assert.Error(t, err)
		assert.Equal(t, false, i.Valid)
	})

	t.Run("invalid", func(t *testing.T) {
		var i Int64
		err := i.UnmarshalJSON(invalidJSON)
		assert.Error(t, err)
		_, ok := err.(*json.SyntaxError)
		assert.Equal(t, true, ok)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, int64(0), i.Int64)
	})
}

func TestInt64_UnmarshalText(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var i Int64
		err := i.UnmarshalText([]byte("12345"))
		assert.NoError(t, err)
		assert.Equal(t, true, i.Valid)
		assert.Equal(t, int64(12345), i.Int64)
	})

	t.Run("empty", func(t *testing.T) {
		var i Int64
		err := i.UnmarshalText([]byte(""))
		assert.NoError(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, int64(0), i.Int64)
	})

	t.Run("nil", func(t *testing.T) {
		var i Int64
		err := i.UnmarshalText([]byte(NilString))
		assert.NoError(t, err)
		assert.Equal(t, false, i.Valid)
		assert.Equal(t, int64(0), i.Int64)
	})
}

func TestInt64_MarshalJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := Int64From(int64(12345))
		data, err := i.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, "12345", string(data))
	})

	t.Run("invalid", func(t *testing.T) {
		i := NewInt64(int64(0), false)
		data, err := i.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, NilString, string(data))
	})
}

func TestInt64_MarshalText(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := Int64From(int64(12345))
		data, err := i.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, "12345", string(data))
	})

	t.Run("invalid", func(t *testing.T) {
		i := NewInt64(int64(0), false)
		data, err := i.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, "", string(data))
	})
}

func TestInt64_Ptr(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := Int64From(int64(12345))
		ptr := i.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, int64(12345), *ptr)
	})

	t.Run("false", func(t *testing.T) {
		i := NewInt64(int64(0), false)
		ptr := i.Ptr()
		assert.Nil(t, ptr)
	})
}

func TestInt64_IsZero(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := Int64From(int64(12345))
		assert.Equal(t, false, i.IsZero())
	})

	t.Run("empty", func(t *testing.T) {
		i := NewInt64(int64(0), true)
		assert.Equal(t, false, i.IsZero())
	})

	t.Run("invalid", func(t *testing.T) {
		i := NewInt64(int64(0), false)
		assert.Equal(t, true, i.IsZero())
	})
}

func TestInt64_SetValid(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := NewInt64(int64(0), false)
		assert.Equal(t, int64(0), i.Int64)
		assert.Equal(t, false, i.Valid)

		i.SetValid(1)
		assert.Equal(t, int64(1), i.Int64)
		assert.Equal(t, true, i.Valid)
	})
}

func TestInt64_ValueOrZero(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := NewInt64(int64(12345), true)
		assert.Equal(t, int64(12345), i.ValueOrZero())
	})

	t.Run("invalid", func(t *testing.T) {
		i := NewInt64(int64(12345), false)
		assert.Equal(t, int64(0), i.ValueOrZero())
	})
}

func TestInt64_ValueOrDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := NewInt64(int64(12345), true)
		assert.Equal(t, int64(12345), i.ValueOrDefault(int64(0)))
	})

	t.Run("invalid", func(t *testing.T) {
		i := NewInt64(int64(0), false)
		assert.Equal(t, int64(12345), i.ValueOrDefault(int64(12345)))
	})
}

func TestInt64_SetDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		i := NewInt64(int64(12345), true)
		i.SetDefault(int64(0))
		assert.Equal(t, int64(12345), i.Int64)
		assert.Equal(t, true, i.Valid)
	})

	t.Run("invalid", func(t *testing.T) {
		i := NewInt64(int64(0), false)
		i.SetDefault(int64(12345))
		assert.Equal(t, int64(12345), i.Int64)
		assert.Equal(t, true, i.Valid)
	})
}

func TestInt64_MarshalBSONValue(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := Int64From(12345)
		tp, data, err := s.MarshalBSONValue()
		assert.NoError(t, err)
		assert.Equal(t, bsontype.Int64, tp)
		assert.Equal(t, int64BSON, data)
	})

	t.Run("invalid", func(t *testing.T) {
		s := NewInt64(0, false)
		tp, data, err := s.MarshalBSONValue()
		assert.NoError(t, err)
		assert.Equal(t, bsontype.Null, tp)
		assert.Equal(t, []byte{}, data)
	})
}

func TestInt64_UnmarshalBSONValue(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var v Int64
		err := v.UnmarshalBSONValue(bsontype.Int64, int64BSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, int64(12345), v.Int64)
	})

	t.Run("int32", func(t *testing.T) {
		var v Int64
		err := v.UnmarshalBSONValue(bsontype.Int32, int32BSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, int64(12345), v.Int64)
	})

	t.Run("struct", func(t *testing.T) {
		var v Int64
		err := v.UnmarshalBSONValue(bsontype.EmbeddedDocument, nullInt64BSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, int64(12345), v.Int64)
	})

	t.Run("invalid type", func(t *testing.T) {
		var v Int64
		err := v.UnmarshalBSONValue(bsontype.Undefined, int64BSON)
		assert.Error(t, err)
		assert.Equal(t, false, v.Valid)
		assert.Equal(t, int64(0), v.Int64)
	})

	t.Run("invalid data", func(t *testing.T) {
		var v Int64
		err := v.UnmarshalBSONValue(bsontype.Int64, []byte{})
		assert.Error(t, err)
		_, ok := err.(bsoncore.InsufficientBytesError)
		assert.Equal(t, true, ok)
		assert.Equal(t, false, v.Valid)
		assert.Equal(t, int64(0), v.Int64)
	})

	t.Run("null", func(t *testing.T) {
		var s Int64
		err := s.UnmarshalBSONValue(bsontype.Null, []byte{})
		assert.NoError(t, err)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, int64(0), s.Int64)
	})

	t.Run("string", func(t *testing.T) {
		var v Int64
		err := v.UnmarshalBSONValue(bsontype.String, intStringBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, int64(12345), v.Int64)
	})
}
