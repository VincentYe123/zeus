package null

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
)

type Bool struct {
	sql.NullBool
}

type bsonBool Bool

func NewBool(b, valid bool) Bool {
	return Bool{
		NullBool: sql.NullBool{
			Bool:  b,
			Valid: valid,
		},
	}
}

func BoolFrom(b bool) Bool {
	return NewBool(b, true)
}

func BoolFromPtr(b *bool) Bool {
	if b == nil {
		return NewBool(false, false)
	}
	return NewBool(*b, true)
}

func (b Bool) ValueOrZero() bool {
	return b.Valid && b.Bool
}

func (b Bool) ValueOrDefault(d bool) bool {
	if !b.Valid {
		return d
	}
	return b.Bool
}

func (b *Bool) SetDefault(d bool) {
	if !b.Valid {
		b.SetValid(d)
	}
}

func (b *Bool) UnmarshalJSON(data []byte) error {
	var v interface{}
	err := json.Unmarshal(data, &v)
	if err != nil {
		return err
	}
	switch x := v.(type) {
	case bool:
		b.Bool = x
	case map[string]interface{}:
		err = json.Unmarshal(data, &b.NullBool)
	case nil:
		b.Valid = false
		return nil
	default:
		err = fmt.Errorf("json: cannot unmarshal %v into Go value of type null.Bool", reflect.TypeOf(v).Name())
	}
	b.Valid = err == nil
	return err
}

func (b *Bool) UnmarshalText(text []byte) error {
	str := string(text)
	switch str {
	case "", NilString:
		b.Valid = false
		return nil
	case "true":
		b.Bool = true
	case "false":
		b.Bool = false
	default:
		b.Valid = false
		return errors.New("invalid input:" + str)
	}
	b.Valid = true
	return nil
}

func (b Bool) MarshalJSON() ([]byte, error) {
	if !b.Valid {
		return []byte(NilString), nil
	}
	if !b.Bool {
		return []byte("false"), nil
	}
	return []byte("true"), nil
}

func (b Bool) MarshalText() ([]byte, error) {
	if !b.Valid {
		return []byte{}, nil
	}
	if !b.Bool {
		return []byte("false"), nil
	}
	return []byte("true"), nil
}

func (b Bool) MarshalBSONValue() (bsontype.Type, []byte, error) {
	if !b.Valid {
		return bsontype.Null, []byte{}, nil
	}
	return bsontype.Boolean, bsoncore.AppendBoolean(nil, b.Bool), nil
}

func (b *Bool) UnmarshalBSONValue(t bsontype.Type, data []byte) error {
	var (
		err error
		rem []byte
		ok  = true
	)
	switch t {
	case bsontype.Null:
		b.Valid = false
	case bsontype.Boolean:
		var v bool
		v, rem, ok = bsoncore.ReadBoolean(data)
		b.Bool = v
		b.Valid = true
	case bsontype.EmbeddedDocument:
		v := new(bsonBool)
		err = bson.Unmarshal(data, v)
		b.Bool = v.Bool
		b.Valid = v.Valid
	case bsontype.Array, bsontype.Binary, bsontype.String, bsontype.CodeWithScope, bsontype.DBPointer,
		bsontype.DateTime, bsontype.Decimal128, bsontype.Double,
		bsontype.Int32, bsontype.Int64, bsontype.JavaScript, bsontype.MaxKey, bsontype.MinKey,
		bsontype.ObjectID, bsontype.Regex, bsontype.Symbol, bsontype.Timestamp, bsontype.Undefined:
		err = fmt.Errorf("bson: cannot unmarshal %v into Go value of type null.Bool", t)
	}
	if !ok {
		err = bsoncore.NewInsufficientBytesError(data, rem)
	}
	if err != nil {
		b.Valid = false
	}
	return err
}

func (b *Bool) SetValid(v bool) {
	b.Bool = v
	b.Valid = true
}

func (b Bool) Ptr() *bool {
	if !b.Valid {
		return nil
	}
	return &b.Bool
}

func (b Bool) IsZero() bool {
	return !b.Valid
}
