package typepkg

import (
	"fmt"
	"reflect"
)

type MapType struct {
	baseType
	keyType   Type
	valueType Type
}

func MapOf(keyType, valueType Type) MapType {
	return MapType{baseType: baseType{name: "map"}, keyType: keyType, valueType: valueType}
}

func (t MapType) KeyType() Type   { return t.keyType }
func (t MapType) ValueType() Type { return t.valueType }

func (t MapType) Cast(obj any) (any, error) {
	value := reflect.ValueOf(obj)
	if !value.IsValid() {
		return nil, fmt.Errorf("cannot cast %T to Map", obj)
	}
	if value.Kind() != reflect.Map {
		return nil, fmt.Errorf("cannot cast %T to Map", obj)
	}

	out := make(map[any]any, value.Len())
	for _, key := range value.MapKeys() {
		ck, err := t.keyType.Cast(key.Interface())
		if err != nil {
			return nil, err
		}
		cv, err := t.valueType.Cast(value.MapIndex(key).Interface())
		if err != nil {
			return nil, err
		}
		out[ck] = cv
	}
	return out, nil
}

func (t MapType) IsCastableTo(targetType Type) bool {
	target, ok := targetType.(MapType)
	if !ok {
		return t.baseType.IsCastableTo(targetType)
	}
	return t.keyType.IsCastableTo(target.KeyType()) && t.valueType.IsCastableTo(target.ValueType())
}

func (t MapType) Equals(other Type) bool {
	target, ok := other.(MapType)
	return ok && t.keyType.Equals(target.keyType) && t.valueType.Equals(target.valueType)
}

func (t MapType) Name() string { return "map[" + t.keyType.Name() + "]" + t.valueType.Name() }
