package null

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
)

type Time struct {
	Time  time.Time
	Valid bool
}

type bsonTime Time

func (t *Time) Scan(value interface{}) error {
	var err error
	switch x := value.(type) {
	case time.Time:
		t.Time = x
	case nil:
		t.Valid = false
		return nil
	default:
		err = fmt.Errorf("null: cannot scan type %T into null.Time: %v", value, value)
	}
	t.Valid = err == nil
	return err
}

func (t Time) Value() (driver.Value, error) {
	if !t.Valid {
		return nil, nil
	}
	return t.Time, nil
}

func NewTime(t time.Time, valid bool) Time {
	return Time{
		Time:  t,
		Valid: valid,
	}
}

func TimeFrom(t time.Time) Time {
	return NewTime(t, true)
}

func TimeFromPtr(t *time.Time) Time {
	if t == nil {
		return NewTime(time.Time{}, false)
	}
	return NewTime(*t, true)
}

func (t Time) ValueOrZero() time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}

func (t Time) ValueOrDefault(d time.Time) time.Time {
	if !t.Valid {
		return d
	}
	return t.Time
}

func (t *Time) SetDefault(d time.Time) {
	if !t.Valid {
		t.SetValid(d)
	}
}

func (t Time) MarshalJSON() ([]byte, error) {
	if !t.Valid {
		return []byte(NilString), nil
	}
	return t.Time.MarshalJSON()
}

func (t *Time) UnmarshalJSON(data []byte) error {
	var v interface{}
	err := json.Unmarshal(data, &v)
	if err != nil {
		return err
	}
	switch x := v.(type) {
	case string:
		err = t.Time.UnmarshalJSON(data)
	case map[string]interface{}:
		ti, tiOK := x["Time"].(string)
		valid, validOK := x["Valid"].(bool)
		if !tiOK || !validOK {
			return fmt.Errorf(`json: unmarshalling object into Go value of type null.Time `+
				`requires key "Time" to be of type string and key "Valid" to be of type bool; `+
				`found %T and %T, respectively`, x["Time"], x["Valid"])
		}
		err = t.Time.UnmarshalText([]byte(ti))
		t.Valid = valid
		return err
	case nil:
		t.Valid = false
		return nil
	default:
		err = fmt.Errorf("json: cannot unmarshal %v into Go value of type null.Time", reflect.TypeOf(v).Name())
	}
	t.Valid = err == nil
	return err
}

func (t Time) MarshalText() ([]byte, error) {
	if !t.Valid {
		return []byte(NilString), nil
	}
	return t.Time.MarshalText()
}

func (t *Time) UnmarshalText(text []byte) error {
	str := string(text)
	if str == "" || str == NilString {
		t.Valid = false
		return nil
	}
	if err := t.Time.UnmarshalText(text); err != nil {
		return err
	}
	t.Valid = true
	return nil
}

func (t Time) MarshalBSONValue() (bsontype.Type, []byte, error) {
	if !t.Valid {
		return bsontype.Null, []byte{}, nil
	}
	return bsontype.DateTime, bsoncore.AppendTime(nil, t.Time), nil
}

func (t *Time) UnmarshalBSONValue(tp bsontype.Type, data []byte) error {
	var (
		err error
		rem []byte
		ok  = true
	)
	switch tp {
	case bsontype.DateTime:
		var v int64
		v, rem, ok = bsoncore.ReadDateTime(data)
		if ok {
			t.Time = time.Unix(0, v*int64(time.Millisecond/time.Nanosecond)).Local()
			t.Valid = true
		}
	case bsontype.Timestamp:
		var v uint32
		v, _, rem, ok = bsoncore.ReadTimestamp(data)
		if ok {
			t.Time = time.Unix(int64(v), 0).Local()
			t.Valid = true
		}
	case bsontype.EmbeddedDocument:
		v := new(bsonTime)
		err = bson.Unmarshal(data, v)
		t.Time = v.Time
		t.Valid = v.Valid
	case bsontype.Null:
		t.Valid = false
	case bsontype.String:
		var str string
		str, rem, ok = bsoncore.ReadString(data)
		if ok {
			t.Time, err = time.Parse(time.RFC3339, str)
			t.Valid = true
		}
	case bsontype.Array, bsontype.Binary, bsontype.CodeWithScope, bsontype.DBPointer,
		bsontype.Int64, bsontype.Decimal128, bsontype.Double,
		bsontype.Boolean, bsontype.JavaScript, bsontype.MaxKey, bsontype.MinKey,
		bsontype.ObjectID, bsontype.Regex, bsontype.Symbol, bsontype.Int32, bsontype.Undefined:
		err = fmt.Errorf("bson: cannot unmarshal %v into Go value of type null.Int64", t)
	}
	if !ok {
		err = bsoncore.NewInsufficientBytesError(data, rem)
	}
	if err != nil {
		t.Valid = false
	}
	return err
}

func (t *Time) SetValid(v time.Time) {
	t.Time = v
	t.Valid = true
}

func (t Time) Ptr() *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func (t Time) IsZero() bool {
	return !t.Valid
}
