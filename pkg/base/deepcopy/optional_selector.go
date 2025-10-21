package deepcopy

import (
	"reflect"
	"strings"
)

// ToTagSelector to标签选择器
var ToTagSelector = func(dc *DeepCopier, src, dst *ProcessorValue) *ProcessorValue {
	if src.GetValueType() != ProcessorValueSingleType || dst.GetValueType() != ProcessorValueStructFieldType {
		return dc.NextSelector(src, dst)
	}

	if !src.IsValid() {
		return dc.NextSelector(src, dst)
	}

	if !dc.IsEnableOptional(FieldToTagName) {
		return dc.NextSelector(src, dst)
	}

	dstTypeField := dst.GetStructField()
	switch src.Type().Kind() {
	case reflect.Ptr:
		res := dc.CurrentSelector(NewSingleProcessorValue(src.GetIndirectValue()), dst)
		if res.IsValid() {
			return res
		}
	case reflect.Struct:
		for i := 0; i < src.NumField(); i++ {
			srcFieldValue := src.Field(i)
			srcFieldType := src.Type().Field(i)

			// 降低取tag频率
			if !strings.Contains(srcFieldType.Tag.Get(TagName), FieldToTagName) {
				continue
			}
			// todo:频繁取tag，会导致cpu过高
			tag := getTags(&srcFieldType)
			toName := tag[FieldToTagName]
			cleanTagsPool(tag)

			if srcFieldType.Anonymous {
				res := dc.CurrentSelector(NewSingleProcessorValue(srcFieldValue), dst)
				if res.IsValid() {
					return res
				}
			}

			if toName == dstTypeField.Name {
				return NewSingleProcessorValue(srcFieldValue)
			}
		}
	// 类型不支持
	case reflect.Invalid, reflect.Bool, reflect.String, reflect.Interface,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128,
		reflect.Map, reflect.Array, reflect.Slice, reflect.Chan, reflect.Func, reflect.UnsafePointer:
		break
	}

	return dc.NextSelector(src, dst)
}
