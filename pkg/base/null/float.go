package null

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
)

type Float struct {
	sql.NullFloat64
}

type bsonFloat Float

func NewFloat(f float64, valid bool) Float {
	return Float{
		NullFloat64: sql.NullFloat64{
			Float64: f,
			Valid:   valid,
		},
	}
}

func FloatFrom(f float64) Float {
	return NewFloat(f, true)
}

func FloatFromPtr(f *float64) Float {
	if f == nil {
		return NewFloat(0, false)
	}
	return NewFloat(*f, true)
}

func (f Float) ValueOrZero() float64 {
	if !f.Valid {
		return 0
	}
	return f.Float64
}

func (f Float) ValueOrDefault(d float64) float64 {
	if !f.Valid {
		return d
	}
	return f.Float64
}

func (f *Float) SetDefault(d float64) {
	if !f.Valid {
		f.SetValid(d)
	}
}

func (f *Float) UnmarshalJSON(data []byte) error {
	var v interface{}
	err := json.Unmarshal(data, &v)
	if err != nil {
		return err
	}
	switch x := v.(type) {
	case float64:
		f.Float64 = x
	case string:
		if x == "" {
			f.Valid = false
			return nil
		}
		f.Float64, err = strconv.ParseFloat(x, 64)
	case map[string]interface{}:
		err = json.Unmarshal(data, &f.NullFloat64)
	case nil:
		f.Valid = false
		return nil
	default:
		err = fmt.Errorf("json: cannot unmarshal %v into Go value of type null.Float", reflect.TypeOf(v).Name())
	}
	f.Valid = err == nil
	return err
}

func (f *Float) UnmarshalText(text []byte) error {
	str := string(text)
	if str == "" || str == NilString {
		f.Valid = false
		return nil
	}
	var err error
	f.Float64, err = strconv.ParseFloat(string(text), 64)
	f.Valid = err == nil
	return err
}

func (f Float) MarshalJSON() ([]byte, error) {
	if !f.Valid {
		return []byte(NilString), nil
	}
	if math.IsInf(f.Float64, 0) || math.IsNaN(f.Float64) {
		return nil, &json.UnsupportedValueError{
			Value: reflect.ValueOf(f.Float64),
			Str:   strconv.FormatFloat(f.Float64, 'g', -1, 64),
		}
	}
	return []byte(strconv.FormatFloat(f.Float64, 'f', -1, 64)), nil
}

func (f Float) MarshalText() ([]byte, error) {
	if !f.Valid {
		return []byte{}, nil
	}
	return []byte(strconv.FormatFloat(f.Float64, 'f', -1, 64)), nil
}

func (f Float) MarshalBSONValue() (bsontype.Type, []byte, error) {
	if !f.Valid {
		return bsontype.Null, []byte{}, nil
	}
	return bsontype.Double, bsoncore.AppendDouble(nil, f.Float64), nil
}

func (f *Float) UnmarshalBSONValue(t bsontype.Type, data []byte) error {
	var (
		err error
		rem []byte
		ok  = true
	)
	switch t {
	case bsontype.Double:
		var v float64
		v, rem, ok = bsoncore.ReadDouble(data)
		f.Float64 = v
		f.Valid = true
	case bsontype.EmbeddedDocument:
		v := new(bsonFloat)
		err = bson.Unmarshal(data, v)
		f.Float64 = v.Float64
		f.Valid = v.Valid
	case bsontype.Null:
		f.Valid = false
	case bsontype.String:
		var str string
		str, rem, ok = bsoncore.ReadString(data)
		f.Float64, err = strconv.ParseFloat(str, 64)
		f.Valid = true
	case bsontype.Array, bsontype.Binary, bsontype.CodeWithScope, bsontype.DBPointer,
		bsontype.DateTime, bsontype.Decimal128, bsontype.Boolean,
		bsontype.Int32, bsontype.Int64, bsontype.JavaScript, bsontype.MaxKey, bsontype.MinKey,
		bsontype.ObjectID, bsontype.Regex, bsontype.Symbol, bsontype.Timestamp, bsontype.Undefined:
		err = fmt.Errorf("bson: cannot unmarshal %v into Go value of type null.Float", t)
	}
	if !ok {
		err = bsoncore.NewInsufficientBytesError(data, rem)
	}
	if err != nil {
		f.Valid = false
	}
	return err
}

func (f *Float) SetValid(n float64) {
	f.Float64 = n
	f.Valid = true
}

func (f Float) Ptr() *float64 {
	if !f.Valid {
		return nil
	}
	return &f.Float64
}

func (f Float) IsZero() bool {
	return !f.Valid
}
