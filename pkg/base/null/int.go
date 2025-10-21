package null

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
)

type Int struct {
	Int   int
	Valid bool
}

func (i *Int) Scan(value interface{}) error {
	if value == nil {
		i.Int, i.Valid = 0, false
		return nil
	}
	var i64 Int64
	if err := i64.Scan(value); err != nil {
		return err
	}
	i.Int, i.Valid = int(i64.Int64), true
	return nil
}

func (i Int) Value() (driver.Value, error) {
	if !i.Valid {
		return nil, nil
	}
	return int64(i.Int), nil
}

type bsonInt Int

func NewInt(i int, valid bool) Int {
	return Int{
		Int:   i,
		Valid: valid,
	}
}

func IntFrom(i int) Int {
	return NewInt(i, true)
}

func IntFromPtr(i *int) Int {
	if i == nil {
		return NewInt(0, false)
	}
	return NewInt(*i, true)
}

func (i Int) ValueOrZero() int {
	if !i.Valid {
		return 0
	}
	return i.Int
}

func (i Int) ValueOrDefault(d int) int {
	if !i.Valid {
		return d
	}
	return i.Int
}

func (i *Int) SetDefault(d int) {
	if !i.Valid {
		i.SetValid(d)
	}
}

func (i *Int) UnmarshalJSON(data []byte) error {
	var v interface{}
	err := json.Unmarshal(data, &v)
	if err != nil {
		return err
	}
	switch x := v.(type) {
	case float64:
		err = json.Unmarshal(data, &i.Int)
	case string:
		if x == "" {
			i.Valid = false
			return nil
		}
		i.Int, err = strconv.Atoi(x)
	case map[string]interface{}:
		ti, tiOK := x["Int"].(float64)
		valid, validOK := x["Valid"].(bool)
		if !tiOK || !validOK {
			return fmt.Errorf(`json: unmarshalling object into Go value of type null.Int `+
				`requires key "Int" to be of type float64 and key "Valid" to be of type bool; `+
				`found %T and %T, respectively`, x["Int"], x["Valid"])
		}
		i.Int = int(ti)
		i.Valid = valid
		return err
	case nil:
		i.Valid = false
		return nil
	default:
		err = fmt.Errorf("json: cannot unmarshal %v into Go value of type null.Int", reflect.TypeOf(v).Name())
	}
	i.Valid = err == nil
	return err
}

func (i *Int) UnmarshalText(text []byte) error {
	str := string(text)
	if str == "" || str == NilString {
		i.Valid = false
		return nil
	}
	var err error
	i.Int, err = strconv.Atoi(string(text))
	i.Valid = err == nil
	return err
}

func (i Int) MarshalJSON() ([]byte, error) {
	if !i.Valid {
		return []byte(NilString), nil
	}
	return []byte(strconv.Itoa(i.Int)), nil
}

func (i Int) MarshalText() ([]byte, error) {
	if !i.Valid {
		return []byte{}, nil
	}
	return []byte(strconv.Itoa(i.Int)), nil
}

func (i Int) MarshalBSONValue() (bsontype.Type, []byte, error) {
	if !i.Valid {
		return bsontype.Null, []byte{}, nil
	}
	return bsontype.Int64, bsoncore.AppendInt64(nil, int64(i.Int)), nil
}

func (i *Int) UnmarshalBSONValue(t bsontype.Type, data []byte) error {
	var (
		err error
		rem []byte
		ok  = true
	)
	switch t {
	case bsontype.Int64:
		var v int64
		v, rem, ok = bsoncore.ReadInt64(data)
		i.Int = int(v)
		i.Valid = true
	case bsontype.Int32:
		var v int32
		v, rem, ok = bsoncore.ReadInt32(data)
		i.Int = int(v)
		i.Valid = true
	case bsontype.EmbeddedDocument:
		v := new(bsonInt)
		err = bson.Unmarshal(data, v)
		i.Int = v.Int
		i.Valid = v.Valid
	case bsontype.Null:
		i.Valid = false
	case bsontype.String:
		var str string
		str, rem, ok = bsoncore.ReadString(data)
		var v int64
		v, err = strconv.ParseInt(str, 10, 64)
		i.Int = int(v)
		i.Valid = true
	case bsontype.Array, bsontype.Binary, bsontype.CodeWithScope, bsontype.DBPointer,
		bsontype.DateTime, bsontype.Decimal128, bsontype.Double,
		bsontype.Boolean, bsontype.JavaScript, bsontype.MaxKey, bsontype.MinKey,
		bsontype.ObjectID, bsontype.Regex, bsontype.Symbol, bsontype.Timestamp, bsontype.Undefined:
		err = fmt.Errorf("bson: cannot unmarshal %v into Go value of type null.Int", t)
	}
	if !ok {
		err = bsoncore.NewInsufficientBytesError(data, rem)
	}
	if err != nil {
		i.Valid = false
	}
	return err
}

func (i *Int) SetValid(n int) {
	i.Int = n
	i.Valid = true
}

func (i Int) Ptr() *int {
	if !i.Valid {
		return nil
	}
	return &i.Int
}

func (i Int) IsZero() bool {
	return !i.Valid
}
