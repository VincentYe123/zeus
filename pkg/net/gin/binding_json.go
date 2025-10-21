package gin

import "reflect"

const DefaultJSON = "default"

func mapJSONByTag(ptr interface{}, tag string) error {
	return mapJSONByPtr(ptr, tag)
}

func mapJSONByPtr(ptr interface{}, tag string) error {
	_, err := mappingJSON(reflect.ValueOf(ptr), emptyField, tag)
	return err
}

func mappingJSON(value reflect.Value, field *reflect.StructField, tag string) (bool, error) {
	if field.Tag.Get(tag) == "-" {
		return false, nil
	}
	vKind := value.Kind()
	// 是指针的话，继续递归
	if vKind == reflect.Ptr {
		var isNew bool
		vPtr := value
		if value.IsNil() {
			isNew = true
			vPtr = reflect.New(value.Type().Elem())
		}
		isSetted, err := mappingJSON(vPtr.Elem(), field, tag)
		if err != nil {
			return false, err
		}
		if isNew && isSetted {
			value.Set(vPtr)
		}
		return isSetted, nil
	}
	// 不是结构体，或者没有嵌套属性
	if vKind != reflect.Struct || !field.Anonymous {
		ok, err := tryToSetJSONValue(value, field, tag)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	// 是结构体
	if vKind == reflect.Struct {
		var isSetted bool
		tValue := value.Type()
		for i := 0; i < value.NumField(); i++ {
			sf := tValue.Field(i)
			if sf.PkgPath != "" && !sf.Anonymous {
				continue
			}
			tField := tValue.Field(i)
			ok, err := mappingJSON(value.Field(i), &tField, tag)
			if err != nil {
				return false, err
			}
			isSetted = isSetted || ok
		}
		return isSetted, nil
	}
	return false, nil
}

func tryToSetJSONValue(value reflect.Value, field *reflect.StructField, tag string) (bool, error) {
	var setOpt setOptions
	var tagValue string
	tagValue = field.Tag.Get(tag)
	tagValue, opts := head(tagValue, ",")
	// 默认是fieldName
	if tagValue == "" {
		tagValue = field.Name
	}
	if tagValue == "" {
		return false, nil
	}
	var opt string
	for len(opts) > 0 {
		opt, opts = head(opts, ",")
		// 解析default tag
		k, v := head(opt, "=")
		if k == DefaultJSON {
			setOpt.defaultValue = v
			setOpt.isDefaultExists = true
		}
	}
	return trySet(value, field, setOpt)
}

func trySet(value reflect.Value, field *reflect.StructField, opt setOptions) (isSetted bool, err error) {
	return setByJSON(value, field, opt)
}

func setByJSON(value reflect.Value, field *reflect.StructField, opt setOptions) (bool, error) {
	if !opt.isDefaultExists {
		return false, nil
	}
	if k := value.Kind(); k == reflect.Slice {
		return true, setSlice([]string{opt.defaultValue}, value, field)
	} else if k == reflect.Array {
		return true, setArray([]string{opt.defaultValue}, value, field)
	} else {
		return true, setWithProperType(opt.defaultValue, value, field)
	}
}
