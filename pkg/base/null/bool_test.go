package null

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
)

var (
	boolJSON     = []byte(`true`)
	nullBoolJSON = []byte(`{"Bool":true,"Valid":true}`)

	boolBSON        = bsoncore.AppendBoolean(nil, true)
	nullBoolBSON, _ = bson.Marshal(bsonBool(BoolFrom(true)))
)

func TestBoolFrom(t *testing.T) {
	t.Run("true", func(t *testing.T) {
		b := BoolFrom(true)
		assert.Equal(t, true, b.Bool)
		assert.Equal(t, true, b.Valid)
	})

	t.Run("false", func(t *testing.T) {
		b := BoolFrom(false)
		assert.Equal(t, false, b.Bool)
		assert.Equal(t, true, b.Valid)
	})

	t.Run("scan valid", func(t *testing.T) {
		var b Bool
		err := b.Scan(true)
		assert.NoError(t, err)
		assert.Equal(t, true, b.Bool)
		assert.Equal(t, true, b.Valid)
	})

	t.Run("scan nil", func(t *testing.T) {
		var b Bool
		err := b.Scan(nil)
		assert.NoError(t, err)
		assert.Equal(t, false, b.Bool)
		assert.Equal(t, false, b.Valid)
	})
}

func TestBoolFromPtr(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		n := true
		b := BoolFromPtr(&n)
		assert.Equal(t, true, b.Bool)
		assert.Equal(t, true, b.Valid)
	})

	t.Run("nil", func(t *testing.T) {
		b := BoolFromPtr(nil)
		assert.Equal(t, false, b.Bool)
		assert.Equal(t, false, b.Valid)
	})
}

func TestBool_UnmarshalJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var b Bool
		err := b.UnmarshalJSON(boolJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, b.Bool)
		assert.Equal(t, true, b.Valid)
	})

	t.Run("struct", func(t *testing.T) {
		var b Bool
		err := b.UnmarshalJSON(nullBoolJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, b.Bool)
		assert.Equal(t, true, b.Valid)
	})

	t.Run("null", func(t *testing.T) {
		var b Bool
		err := b.UnmarshalJSON(nullJSON)
		assert.NoError(t, err)
		assert.Equal(t, false, b.Bool)
		assert.Equal(t, false, b.Valid)
	})

	t.Run("int", func(t *testing.T) {
		var b Bool
		err := b.UnmarshalJSON(intJSON)
		assert.Error(t, err)
		assert.Equal(t, false, b.Bool)
		assert.Equal(t, false, b.Valid)
	})

	t.Run("invalid", func(t *testing.T) {
		var b Bool
		err := b.UnmarshalJSON(invalidJSON)
		assert.Error(t, err)
		_, ok := err.(*json.SyntaxError)
		assert.Equal(t, true, ok)
		assert.Equal(t, false, b.Bool)
		assert.Equal(t, false, b.Valid)
	})
}

func TestBool_UnmarshalText(t *testing.T) {
	t.Run("true", func(t *testing.T) {
		var b Bool
		err := b.UnmarshalText([]byte("true"))
		assert.NoError(t, err)
		assert.Equal(t, true, b.Bool)
		assert.Equal(t, true, b.Valid)
	})

	t.Run("false", func(t *testing.T) {
		var b Bool
		err := b.UnmarshalText([]byte("false"))
		assert.NoError(t, err)
		assert.Equal(t, false, b.Bool)
		assert.Equal(t, true, b.Valid)
	})

	t.Run("empty", func(t *testing.T) {
		var b Bool
		err := b.UnmarshalText([]byte(""))
		assert.NoError(t, err)
		assert.Equal(t, false, b.Bool)
		assert.Equal(t, false, b.Valid)
	})

	t.Run("nil", func(t *testing.T) {
		var b Bool
		err := b.UnmarshalText([]byte(NilString))
		assert.NoError(t, err)
		assert.Equal(t, false, b.Bool)
		assert.Equal(t, false, b.Valid)
	})

	t.Run("invalid", func(t *testing.T) {
		var b Bool
		err := b.UnmarshalText([]byte(":D"))
		assert.Error(t, err)
		assert.Equal(t, false, b.Bool)
		assert.Equal(t, false, b.Valid)
	})
}

func TestBool_MarshalJSON(t *testing.T) {
	t.Run("true", func(t *testing.T) {
		b := BoolFrom(true)
		data, err := b.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, "true", string(data))
	})

	t.Run("false", func(t *testing.T) {
		b := NewBool(false, true)
		data, err := b.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, "false", string(data))
	})

	t.Run("null", func(t *testing.T) {
		b := NewBool(false, false)
		data, err := b.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, "null", string(data))
	})
}

func TestBool_MarshalText(t *testing.T) {
	t.Run("true", func(t *testing.T) {
		b := BoolFrom(true)
		data, err := b.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, "true", string(data))
	})

	t.Run("false", func(t *testing.T) {
		b := NewBool(false, true)
		data, err := b.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, "false", string(data))
	})

	t.Run("empty", func(t *testing.T) {
		b := NewBool(false, false)
		data, err := b.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, "", string(data))
	})
}

func TestBool_Ptr(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		b := BoolFrom(true)
		ptr := b.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, true, *ptr)
	})

	t.Run("false", func(t *testing.T) {
		b := NewBool(false, false)
		ptr := b.Ptr()
		assert.Nil(t, ptr)
	})
}

func TestBool_IsZero(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		b := BoolFrom(true)
		assert.Equal(t, false, b.IsZero())
	})

	t.Run("false", func(t *testing.T) {
		b := NewBool(false, true)
		assert.Equal(t, false, b.IsZero())
	})

	t.Run("invalid", func(t *testing.T) {
		b := NewBool(false, false)
		assert.Equal(t, true, b.IsZero())
	})
}

func TestBool_SetValid(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		b := NewBool(false, false)
		assert.Equal(t, false, b.Bool)
		assert.Equal(t, false, b.Valid)

		b.SetValid(true)
		assert.Equal(t, true, b.Bool)
		assert.Equal(t, true, b.Valid)
	})
}

func TestBool_ValueOrZero(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		b := NewBool(true, true)
		assert.Equal(t, true, b.ValueOrZero())
	})

	t.Run("invalid", func(t *testing.T) {
		b := NewBool(true, false)
		assert.Equal(t, false, b.ValueOrZero())
	})
}

func TestBool_ValueOrDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		b := NewBool(true, true)
		assert.Equal(t, true, b.ValueOrDefault(false))
	})

	t.Run("invalid", func(t *testing.T) {
		b := NewBool(false, false)
		assert.Equal(t, true, b.ValueOrDefault(true))
	})
}

func TestBool_SetDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		b := NewBool(true, true)
		b.SetDefault(false)
		assert.Equal(t, true, b.Bool)
		assert.Equal(t, true, b.Valid)
	})

	t.Run("invalid", func(t *testing.T) {
		b := NewBool(false, false)
		b.SetDefault(true)
		assert.Equal(t, true, b.Bool)
		assert.Equal(t, true, b.Valid)
	})
}

func TestBool_MarshalBSONValue(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := BoolFrom(true)
		tp, data, err := s.MarshalBSONValue()
		assert.NoError(t, err)
		assert.Equal(t, bsontype.Boolean, tp)
		assert.Equal(t, boolBSON, data)
	})

	t.Run("invalid", func(t *testing.T) {
		s := NewBool(true, false)
		tp, data, err := s.MarshalBSONValue()
		assert.NoError(t, err)
		assert.Equal(t, bsontype.Null, tp)
		assert.Equal(t, []byte{}, data)
	})
}

func TestBool_UnmarshalBSONValue(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var v Bool
		err := v.UnmarshalBSONValue(bsontype.Boolean, boolBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, true, v.Bool)
	})

	t.Run("struct", func(t *testing.T) {
		var v Bool
		err := v.UnmarshalBSONValue(bsontype.EmbeddedDocument, nullBoolBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, true, v.Bool)
	})

	t.Run("invalid type", func(t *testing.T) {
		var v Bool
		err := v.UnmarshalBSONValue(bsontype.Undefined, boolBSON)
		assert.Error(t, err)
		assert.Equal(t, false, v.Valid)
		assert.Equal(t, false, v.Bool)
	})

	t.Run("invalid data", func(t *testing.T) {
		var v Bool
		err := v.UnmarshalBSONValue(bsontype.Boolean, []byte{})
		assert.Error(t, err)
		_, ok := err.(bsoncore.InsufficientBytesError)
		assert.Equal(t, true, ok)
		assert.Equal(t, false, v.Valid)
		assert.Equal(t, false, v.Bool)
	})

	t.Run("null", func(t *testing.T) {
		var s Bool
		err := s.UnmarshalBSONValue(bsontype.Null, []byte{})
		assert.NoError(t, err)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, false, s.Bool)
	})
}
