package null

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
)

type Int64 struct {
	sql.NullInt64
}

type bsonInt64 Int64

func NewInt64(i int64, valid bool) Int64 {
	return Int64{
		NullInt64: sql.NullInt64{
			Int64: i,
			Valid: valid,
		},
	}
}

func Int64From(i int64) Int64 {
	return NewInt64(i, true)
}

func Int64FromPtr(i *int64) Int64 {
	if i == nil {
		return NewInt64(0, false)
	}
	return NewInt64(*i, true)
}

func (i Int64) ValueOrZero() int64 {
	if !i.Valid {
		return 0
	}
	return i.Int64
}

func (i Int64) ValueOrDefault(d int64) int64 {
	if !i.Valid {
		return d
	}
	return i.Int64
}

func (i *Int64) SetDefault(d int64) {
	if !i.Valid {
		i.SetValid(d)
	}
}

func (i *Int64) UnmarshalJSON(data []byte) error {
	var v interface{}
	err := json.Unmarshal(data, &v)
	if err != nil {
		return err
	}
	switch x := v.(type) {
	case float64:
		err = json.Unmarshal(data, &i.Int64)
	case string:
		if x == "" {
			i.Valid = false
			return nil
		}
		i.Int64, err = strconv.ParseInt(x, 10, 64)
	case map[string]interface{}:
		err = json.Unmarshal(data, &i.NullInt64)
	case nil:
		i.Valid = false
		return nil
	default:
		err = fmt.Errorf("json: cannot unmarshal %v into Go value of type null.Int64", reflect.TypeOf(v).Name())
	}
	i.Valid = err == nil
	return err
}

func (i *Int64) UnmarshalText(text []byte) error {
	str := string(text)
	if str == "" || str == NilString {
		i.Valid = false
		return nil
	}
	var err error
	i.Int64, err = strconv.ParseInt(string(text), 10, 64)
	i.Valid = err == nil
	return err
}

func (i Int64) MarshalJSON() ([]byte, error) {
	if !i.Valid {
		return []byte(NilString), nil
	}
	return []byte(strconv.FormatInt(i.Int64, 10)), nil
}

func (i Int64) MarshalText() ([]byte, error) {
	if !i.Valid {
		return []byte{}, nil
	}
	return []byte(strconv.FormatInt(i.Int64, 10)), nil
}

func (i Int64) MarshalBSONValue() (bsontype.Type, []byte, error) {
	if !i.Valid {
		return bsontype.Null, []byte{}, nil
	}
	return bsontype.Int64, bsoncore.AppendInt64(nil, i.Int64), nil
}

func (i *Int64) UnmarshalBSONValue(t bsontype.Type, data []byte) error {
	var (
		err error
		rem []byte
		ok  = true
	)
	switch t {
	case bsontype.Int64:
		var v int64
		v, rem, ok = bsoncore.ReadInt64(data)
		i.Int64 = v
		i.Valid = true
	case bsontype.Int32:
		var v int32
		v, rem, ok = bsoncore.ReadInt32(data)
		i.Int64 = int64(v)
		i.Valid = true
	case bsontype.EmbeddedDocument:
		v := new(bsonInt64)
		err = bson.Unmarshal(data, v)
		i.Int64 = v.Int64
		i.Valid = v.Valid
	case bsontype.Null:
		i.Valid = false
	case bsontype.String:
		var str string
		str, rem, ok = bsoncore.ReadString(data)
		var v int64
		v, err = strconv.ParseInt(str, 10, 64)
		i.Int64 = v
		i.Valid = true
	case bsontype.Array, bsontype.Binary, bsontype.CodeWithScope, bsontype.DBPointer,
		bsontype.DateTime, bsontype.Decimal128, bsontype.Double,
		bsontype.Boolean, bsontype.JavaScript, bsontype.MaxKey, bsontype.MinKey,
		bsontype.ObjectID, bsontype.Regex, bsontype.Symbol, bsontype.Timestamp, bsontype.Undefined:
		err = fmt.Errorf("bson: cannot unmarshal %v into Go value of type null.Int64", t)
	}
	if !ok {
		err = bsoncore.NewInsufficientBytesError(data, rem)
	}
	if err != nil {
		i.Valid = false
	}
	return err
}

func (i *Int64) SetValid(n int64) {
	i.Int64 = n
	i.Valid = true
}

func (i Int64) Ptr() *int64 {
	if !i.Valid {
		return nil
	}
	return &i.Int64
}

func (i Int64) IsZero() bool {
	return !i.Valid
}
