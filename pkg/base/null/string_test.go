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
	stringJSON     = []byte(`"test"`)
	nullStringJSON = []byte(`{"String":"test","Valid":true}`)

	blankJSON   = []byte(`""`)
	nullJSON    = []byte(`null`)
	invalidJSON = []byte(`:)`)

	stringBSON        = bsoncore.AppendString(nil, "test")
	nullStringBSON, _ = bson.Marshal(bsonString(StringFrom("test")))
)

func TestStringFrom(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := StringFrom("test")
		assert.Equal(t, true, s.Valid)
		assert.Equal(t, "test", s.String)
	})

	t.Run("zero", func(t *testing.T) {
		s := StringFrom("")
		assert.Equal(t, true, s.Valid)
		assert.Equal(t, "", s.String)
	})

	t.Run("scan valid", func(t *testing.T) {
		var s String
		err := s.Scan("test")
		assert.NoError(t, err)
		assert.Equal(t, "test", s.String)
		assert.Equal(t, true, s.Valid)
	})

	t.Run("scan nil", func(t *testing.T) {
		var s String
		err := s.Scan(nil)
		assert.NoError(t, err)
		assert.Equal(t, "", s.String)
		assert.Equal(t, false, s.Valid)
	})
}

func TestStringFromPtr(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		n := "test"
		s := StringFromPtr(&n)
		assert.Equal(t, true, s.Valid)
		assert.Equal(t, "test", s.String)
	})

	t.Run("nil", func(t *testing.T) {
		s := StringFromPtr(nil)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, "", s.String)
	})
}

func TestString_UnmarshalJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var s String
		err := s.UnmarshalJSON(stringJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, s.Valid)
		assert.Equal(t, "test", s.String)
	})

	t.Run("struct", func(t *testing.T) {
		var s String
		err := s.UnmarshalJSON(nullStringJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, s.Valid)
		assert.Equal(t, "test", s.String)
	})

	t.Run("null", func(t *testing.T) {
		var s String
		err := s.UnmarshalJSON(nullJSON)
		assert.NoError(t, err)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, "", s.String)
	})

	t.Run("blank", func(t *testing.T) {
		var s String
		err := s.UnmarshalJSON(blankJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, s.Valid)
		assert.Equal(t, "", s.String)
	})

	t.Run("bool", func(t *testing.T) {
		var s String
		err := s.UnmarshalJSON(boolJSON)
		assert.Error(t, err)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, "", s.String)
	})

	t.Run("invalid", func(t *testing.T) {
		var s String
		err := s.UnmarshalJSON(invalidJSON)
		assert.Error(t, err)
		_, ok := err.(*json.SyntaxError)
		assert.Equal(t, true, ok)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, "", s.String)
	})
}

func TestString_UnmarshalText(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var s String
		err := s.UnmarshalText([]byte("test"))
		assert.NoError(t, err)
		assert.Equal(t, true, s.Valid)
		assert.Equal(t, "test", s.String)
	})

	t.Run("empty", func(t *testing.T) {
		var s String
		err := s.UnmarshalText([]byte(""))
		assert.NoError(t, err)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, "", s.String)
	})

	t.Run("nil", func(t *testing.T) {
		var s String
		err := s.UnmarshalText([]byte(NilString))
		assert.NoError(t, err)
		assert.Equal(t, true, s.Valid)
		assert.Equal(t, "null", s.String)
	})
}

func TestString_MarshalJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := StringFrom("test")
		data, err := s.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, `"test"`, string(data))
	})

	t.Run("invalid", func(t *testing.T) {
		s := NewString("", false)
		data, err := s.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, NilString, string(data))
	})
}

func TestString_MarshalText(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := StringFrom("test")
		data, err := s.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, "test", string(data))
	})

	t.Run("invalid", func(t *testing.T) {
		s := NewString("", false)
		data, err := s.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, "", string(data))
	})
}

func TestString_Ptr(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := StringFrom("test")
		ptr := s.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, "test", *ptr)
	})

	t.Run("false", func(t *testing.T) {
		s := NewString("", false)
		ptr := s.Ptr()
		assert.Nil(t, ptr)
	})
}

func TestString_IsZero(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := StringFrom("test")
		assert.Equal(t, false, s.IsZero())
	})

	t.Run("empty", func(t *testing.T) {
		s := NewString("", true)
		assert.Equal(t, false, s.IsZero())
	})

	t.Run("invalid", func(t *testing.T) {
		s := NewString("", false)
		assert.Equal(t, true, s.IsZero())
	})
}

func TestString_SetValid(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := NewString("", false)
		assert.Equal(t, "", s.String)
		assert.Equal(t, false, s.Valid)

		s.SetValid("test")
		assert.Equal(t, "test", s.String)
		assert.Equal(t, true, s.Valid)
	})
}

func TestString_ValueOrZero(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := NewString("test", true)
		assert.Equal(t, "test", s.ValueOrZero())
	})

	t.Run("invalid", func(t *testing.T) {
		s := NewString("test", false)
		assert.Equal(t, "", s.ValueOrZero())
	})
}

func TestString_ValueOrDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := NewString("test", true)
		assert.Equal(t, "test", s.ValueOrDefault(""))
	})

	t.Run("invalid", func(t *testing.T) {
		s := NewString("", false)
		assert.Equal(t, "test", s.ValueOrDefault("test"))
	})
}

func TestString_SetDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := NewString("test", true)
		s.SetDefault("")
		assert.Equal(t, "test", s.String)
		assert.Equal(t, true, s.Valid)
	})

	t.Run("invalid", func(t *testing.T) {
		s := NewString("", false)
		s.SetDefault("test")
		assert.Equal(t, "test", s.String)
		assert.Equal(t, true, s.Valid)
	})
}

func TestString_MarshalBSONValue(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := StringFrom("test")
		tp, data, err := s.MarshalBSONValue()
		assert.NoError(t, err)
		assert.Equal(t, bsontype.String, tp)
		assert.Equal(t, stringBSON, data)
	})

	t.Run("invalid", func(t *testing.T) {
		s := NewString("", false)
		tp, data, err := s.MarshalBSONValue()
		assert.NoError(t, err)
		assert.Equal(t, bsontype.Null, tp)
		assert.Equal(t, []byte{}, data)
	})
}

func TestString_UnmarshalBSONValue(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var s String
		err := s.UnmarshalBSONValue(bsontype.String, stringBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, s.Valid)
		assert.Equal(t, "test", s.String)
	})

	t.Run("struct", func(t *testing.T) {
		var s String
		err := s.UnmarshalBSONValue(bsontype.EmbeddedDocument, nullStringBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, s.Valid)
		assert.Equal(t, "test", s.String)
	})

	t.Run("invalid type", func(t *testing.T) {
		var s String
		err := s.UnmarshalBSONValue(bsontype.Undefined, stringBSON)
		assert.Error(t, err)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, "", s.String)
	})

	t.Run("invalid data", func(t *testing.T) {
		var s String
		err := s.UnmarshalBSONValue(bsontype.String, []byte{})
		assert.Error(t, err)
		_, ok := err.(bsoncore.InsufficientBytesError)
		assert.Equal(t, true, ok)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, "", s.String)
	})

	t.Run("null", func(t *testing.T) {
		var s String
		err := s.UnmarshalBSONValue(bsontype.Null, []byte{})
		assert.NoError(t, err)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, "", s.String)
	})
}
