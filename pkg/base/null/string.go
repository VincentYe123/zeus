package null

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
)

type String struct {
	sql.NullString
}

type bsonString String

func StringFrom(s string) String {
	return NewString(s, true)
}

func StringFromPtr(s *string) String {
	if s == nil {
		return NewString("", false)
	}
	return NewString(*s, true)
}

func (s String) ValueOrZero() string {
	if !s.Valid {
		return ""
	}
	return s.String
}

func (s String) ValueOrDefault(d string) string {
	if !s.Valid {
		return d
	}
	return s.String
}

func (s *String) SetDefault(d string) {
	if !s.Valid {
		s.SetValid(d)
	}
}

func NewString(s string, valid bool) String {
	return String{
		NullString: sql.NullString{
			String: s,
			Valid:  valid,
		},
	}
}

func (s *String) UnmarshalJSON(data []byte) error {
	var v interface{}
	err := json.Unmarshal(data, &v)
	if err != nil {
		return err
	}
	switch x := v.(type) {
	case string:
		s.String = x
	case map[string]interface{}:
		err = json.Unmarshal(data, &s.NullString)
	case nil:
		s.Valid = false
		return nil
	default:
		err = fmt.Errorf("json: cannot unmarshal %v into Go value of type null.String", reflect.TypeOf(v).Name())
	}
	s.Valid = err == nil
	return err
}

func (s String) MarshalJSON() ([]byte, error) {
	if !s.Valid {
		return []byte(NilString), nil
	}
	return json.Marshal(s.String)
}

func (s String) MarshalText() ([]byte, error) {
	if !s.Valid {
		return []byte{}, nil
	}
	return []byte(s.String), nil
}

func (s String) MarshalBSONValue() (bsontype.Type, []byte, error) {
	if !s.Valid {
		return bsontype.Null, []byte{}, nil
	}
	return bsontype.String, bsoncore.AppendString(nil, s.String), nil
}

func (s *String) UnmarshalBSONValue(t bsontype.Type, data []byte) error {
	var (
		err error
		rem []byte
		ok  = true
	)
	switch t {
	case bsontype.String:
		var str string
		str, rem, ok = bsoncore.ReadString(data)
		s.String = str
		s.Valid = true
	case bsontype.EmbeddedDocument:
		v := new(bsonString)
		err = bson.Unmarshal(data, v)
		s.String = v.String
		s.Valid = v.Valid
	case bsontype.Null:
		s.Valid = false
	case bsontype.Array, bsontype.Binary, bsontype.Boolean, bsontype.CodeWithScope, bsontype.DBPointer,
		bsontype.DateTime, bsontype.Decimal128, bsontype.Double,
		bsontype.Int32, bsontype.Int64, bsontype.JavaScript, bsontype.MaxKey, bsontype.MinKey,
		bsontype.ObjectID, bsontype.Regex, bsontype.Symbol, bsontype.Timestamp, bsontype.Undefined:
		err = fmt.Errorf("bson: cannot unmarshal %v into Go value of type null.String", t)
	}
	if !ok {
		err = bsoncore.NewInsufficientBytesError(data, rem)
	}
	if err != nil {
		s.Valid = false
	}
	return err
}

func (s *String) UnmarshalText(text []byte) error {
	s.String = string(text)
	s.Valid = s.String != ""
	return nil
}

func (s *String) SetValid(v string) {
	s.String = v
	s.Valid = true
}

func (s String) Ptr() *string {
	if !s.Valid {
		return nil
	}
	return &s.String
}

func (s String) IsZero() bool {
	return !s.Valid
}
