package null

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
)

var (
	timeString   = "2012-12-21T21:21:21Z"
	timeJSON     = []byte(`"` + timeString + `"`)
	timeValue, _ = time.Parse(time.RFC3339, timeString)
	timeObject   = []byte(`{"Time":"2012-12-21T21:21:21Z","Valid":true}`)
	nullObject   = []byte(`{"Time":"0001-01-01T00:00:00Z","Valid":false}`)
	badObject    = []byte(`{"hello": "world"}`)

	dataTimeBSON    = bsoncore.AppendTime(nil, timeValue)
	timestampBSON   = bsoncore.AppendTimestamp(nil, uint32(timeValue.Unix()), 1)
	timeStringBSON  = bsoncore.AppendString(nil, timeString)
	nullTimeBSON, _ = bson.Marshal(bsonTime(TimeFrom(timeValue)))
)

func TestTimeFrom(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		ti := TimeFrom(timeValue)
		assert.Equal(t, true, ti.Valid)
		assert.Equal(t, timeValue, ti.Time)
	})

	t.Run("zero", func(t *testing.T) {
		ti := TimeFrom(time.Time{})
		assert.Equal(t, true, ti.Valid)
		assert.Equal(t, time.Time{}, ti.Time)
	})

	t.Run("scan valid", func(t *testing.T) {
		var ti Time
		err := ti.Scan(timeValue)
		assert.NoError(t, err)
		assert.Equal(t, timeValue, ti.Time)
		assert.Equal(t, true, ti.Valid)
	})

	t.Run("scan nil", func(t *testing.T) {
		var ti Time
		err := ti.Scan(nil)
		assert.NoError(t, err)
		assert.Equal(t, time.Time{}, ti.Time)
		assert.Equal(t, false, ti.Valid)
	})

	t.Run("scan invalid", func(t *testing.T) {
		var ti Time
		err := ti.Scan(int64(42))
		assert.Error(t, err)
		assert.Equal(t, time.Time{}, ti.Time)
		assert.Equal(t, false, ti.Valid)
	})

	t.Run("value", func(t *testing.T) {
		ti := TimeFrom(timeValue)
		v, err := ti.Value()
		assert.NoError(t, err)
		assert.Equal(t, timeValue, v.(time.Time))
	})

	t.Run("invalid value", func(t *testing.T) {
		ti := NewTime(time.Time{}, false)
		v, err := ti.Value()
		assert.NoError(t, err)
		assert.Nil(t, v)
	})
}

func TestTimeFromPtr(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		n := timeValue
		ti := TimeFromPtr(&n)
		assert.Equal(t, true, ti.Valid)
		assert.Equal(t, timeValue, ti.Time)
	})

	t.Run("nil", func(t *testing.T) {
		ti := TimeFromPtr(nil)
		assert.Equal(t, false, ti.Valid)
		assert.Equal(t, time.Time{}, ti.Time)
	})
}

func TestTime_UnmarshalJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var ti Time
		err := ti.UnmarshalJSON(timeJSON)
		assert.NoError(t, err)
		assert.Equal(t, true, ti.Valid)
		assert.Equal(t, timeValue, ti.Time)
	})

	t.Run("struct", func(t *testing.T) {
		var ti Time
		err := ti.UnmarshalJSON(timeObject)
		assert.NoError(t, err)
		assert.Equal(t, true, ti.Valid)
		assert.Equal(t, timeValue, ti.Time)
	})

	t.Run("invalid struct", func(t *testing.T) {
		var ti Time
		err := ti.UnmarshalJSON(nullObject)
		assert.NoError(t, err)
		assert.Equal(t, false, ti.Valid)
		assert.Equal(t, time.Time{}, ti.Time)
	})

	t.Run("bad struct", func(t *testing.T) {
		var ti Time
		err := ti.UnmarshalJSON(badObject)
		assert.Error(t, err)
		assert.Equal(t, false, ti.Valid)
		assert.Equal(t, time.Time{}, ti.Time)
	})

	t.Run("null", func(t *testing.T) {
		var ti Time
		err := ti.UnmarshalJSON(nullJSON)
		assert.NoError(t, err)
		assert.Equal(t, false, ti.Valid)
		assert.Equal(t, time.Time{}, ti.Time)
	})

	t.Run("blank", func(t *testing.T) {
		var ti Time
		err := ti.UnmarshalJSON(blankJSON)
		assert.Error(t, err)
		assert.Equal(t, false, ti.Valid)
		assert.Equal(t, time.Time{}, ti.Time)
	})

	t.Run("bool", func(t *testing.T) {
		var ti Time
		err := ti.UnmarshalJSON(boolJSON)
		assert.Error(t, err)
		assert.Equal(t, false, ti.Valid)
		assert.Equal(t, time.Time{}, ti.Time)
	})

	t.Run("invalid", func(t *testing.T) {
		var ti Time
		err := ti.UnmarshalJSON(invalidJSON)
		assert.Error(t, err)
		_, ok := err.(*json.SyntaxError)
		assert.Equal(t, true, ok)
		assert.Equal(t, false, ti.Valid)
		assert.Equal(t, time.Time{}, ti.Time)
	})
}

func TestTime_UnmarshalText(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var ti Time
		err := ti.UnmarshalText([]byte(timeString))
		assert.NoError(t, err)
		assert.Equal(t, true, ti.Valid)
		assert.Equal(t, timeValue, ti.Time)
	})

	t.Run("empty", func(t *testing.T) {
		var ti Time
		err := ti.UnmarshalText([]byte(""))
		assert.NoError(t, err)
		assert.Equal(t, false, ti.Valid)
		assert.Equal(t, time.Time{}, ti.Time)
	})

	t.Run("invalid", func(t *testing.T) {
		var ti Time
		err := ti.UnmarshalText([]byte("hello world"))
		assert.Error(t, err)
		assert.Equal(t, false, ti.Valid)
		assert.Equal(t, time.Time{}, ti.Time)
	})

	t.Run("nil", func(t *testing.T) {
		var ti Time
		err := ti.UnmarshalText([]byte(NilString))
		assert.NoError(t, err)
		assert.Equal(t, false, ti.Valid)
		assert.Equal(t, time.Time{}, ti.Time)
	})
}

func TestTime_MarshalJSON(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		ti := TimeFrom(timeValue)
		data, err := ti.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, string(timeJSON), string(data))
	})

	t.Run("invalid", func(t *testing.T) {
		ti := NewTime(time.Time{}, false)
		data, err := ti.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, NilString, string(data))
	})
}

func TestTime_MarshalText(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		ti := TimeFrom(timeValue)
		data, err := ti.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, timeString, string(data))
	})

	t.Run("invalid", func(t *testing.T) {
		ti := NewTime(time.Time{}, false)
		data, err := ti.MarshalText()
		assert.NoError(t, err)
		assert.Equal(t, NilString, string(data))
	})
}

func TestTime_Ptr(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		ti := TimeFrom(timeValue)
		ptr := ti.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, timeValue, *ptr)
	})

	t.Run("false", func(t *testing.T) {
		ti := NewTime(time.Time{}, false)
		ptr := ti.Ptr()
		assert.Nil(t, ptr)
	})
}

func TestTime_IsZero(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		ti := TimeFrom(timeValue)
		assert.Equal(t, false, ti.IsZero())
	})

	t.Run("empty", func(t *testing.T) {
		ti := NewTime(time.Time{}, true)
		assert.Equal(t, false, ti.IsZero())
	})

	t.Run("invalid", func(t *testing.T) {
		ti := NewTime(time.Time{}, false)
		assert.Equal(t, true, ti.IsZero())
	})
}

func TestTime_SetValid(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		ti := NewTime(time.Time{}, false)
		assert.Equal(t, time.Time{}, ti.Time)
		assert.Equal(t, false, ti.Valid)

		ti.SetValid(timeValue)
		assert.Equal(t, timeValue, ti.Time)
		assert.Equal(t, true, ti.Valid)
	})
}

func TestTime_ValueOrZero(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		ti := NewTime(timeValue, true)
		assert.Equal(t, timeValue, ti.ValueOrZero())
	})

	t.Run("invalid", func(t *testing.T) {
		ti := NewTime(timeValue, false)
		assert.Equal(t, time.Time{}, ti.ValueOrZero())
	})
}

func TestTime_ValueOrDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		ti := NewTime(timeValue, true)
		assert.Equal(t, timeValue, ti.ValueOrDefault(time.Time{}))
	})

	t.Run("invalid", func(t *testing.T) {
		ti := NewTime(time.Time{}, false)
		assert.Equal(t, timeValue, ti.ValueOrDefault(timeValue))
	})
}

func TestTime_SetDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		ti := NewTime(timeValue, true)
		ti.SetDefault(time.Time{})
		assert.Equal(t, timeValue, ti.Time)
		assert.Equal(t, true, ti.Valid)
	})

	t.Run("invalid", func(t *testing.T) {
		ti := NewTime(time.Time{}, false)
		ti.SetDefault(timeValue)
		assert.Equal(t, timeValue, ti.Time)
		assert.Equal(t, true, ti.Valid)
	})
}

func TestTime_MarshalBSONValue(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		s := TimeFrom(timeValue)
		tp, data, err := s.MarshalBSONValue()
		assert.NoError(t, err)
		assert.Equal(t, bsontype.DateTime, tp)
		assert.Equal(t, dataTimeBSON, data)
	})

	t.Run("invalid", func(t *testing.T) {
		s := NewTime(time.Time{}, false)
		tp, data, err := s.MarshalBSONValue()
		assert.NoError(t, err)
		assert.Equal(t, bsontype.Null, tp)
		assert.Equal(t, []byte{}, data)
	})
}

func TestTime_UnmarshalBSONValue(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		var v Time
		err := v.UnmarshalBSONValue(bsontype.DateTime, dataTimeBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, timeValue.Local(), v.Time)
	})

	t.Run("timestamp", func(t *testing.T) {
		var v Time
		err := v.UnmarshalBSONValue(bsontype.Timestamp, timestampBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, timeValue.Local(), v.Time)
	})

	t.Run("struct", func(t *testing.T) {
		var v Time
		err := v.UnmarshalBSONValue(bsontype.EmbeddedDocument, nullTimeBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, timeValue, v.Time)
	})

	t.Run("invalid type", func(t *testing.T) {
		var v Time
		err := v.UnmarshalBSONValue(bsontype.Undefined, dataTimeBSON)
		assert.Error(t, err)
		assert.Equal(t, false, v.Valid)
		assert.Equal(t, time.Time{}, v.Time)
	})

	t.Run("invalid data", func(t *testing.T) {
		var v Time
		err := v.UnmarshalBSONValue(bsontype.DateTime, []byte{})
		assert.Error(t, err)
		_, ok := err.(bsoncore.InsufficientBytesError)
		assert.Equal(t, true, ok)
		assert.Equal(t, false, v.Valid)
		assert.Equal(t, time.Time{}, v.Time)
	})

	t.Run("null", func(t *testing.T) {
		var s Time
		err := s.UnmarshalBSONValue(bsontype.Null, []byte{})
		assert.NoError(t, err)
		assert.Equal(t, false, s.Valid)
		assert.Equal(t, time.Time{}, s.Time)
	})

	t.Run("string", func(t *testing.T) {
		var v Time
		err := v.UnmarshalBSONValue(bsontype.String, timeStringBSON)
		assert.NoError(t, err)
		assert.Equal(t, true, v.Valid)
		assert.Equal(t, timeValue, v.Time)
	})
}
