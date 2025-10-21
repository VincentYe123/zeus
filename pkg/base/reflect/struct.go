package reflect

import (
	"reflect"

	jsoniter "github.com/json-iterator/go"
	"github.com/pkg/errors"
)

// 结构体转字典
func StructToMap(obj interface{}) (map[string]interface{}, error) {
	return StructToMapByJSON(obj)
}

// 结构体转字典，json实现
func StructToMapByJSON(obj interface{}) (map[string]interface{}, error) {
	json := jsoniter.ConfigCompatibleWithStandardLibrary

	m := make(map[string]interface{})
	jsonString, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(jsonString, &m)
	if err != nil {
		return nil, err
	}

	return m, nil
}

// interface转interface数组，反射实现
func InterfaceToSlice(obj interface{}) ([]interface{}, error) {
	v := reflect.ValueOf(obj)
	if v.Kind() != reflect.Slice {
		return nil, errors.New("obj type is not slice")
	}

	l := v.Len()
	res := make([]interface{}, l)
	for i := 0; i < l; i++ {
		res[i] = v.Index(i).Interface()
	}

	return res, nil
}
