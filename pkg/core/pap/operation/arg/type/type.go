package typepkg

import "reflect"

type Type interface {
	Cast(obj any) (any, error)
	IsCastableTo(targetType Type) bool
	Equals(other Type) bool
	Name() string
}

func ResolveTypeOfObject(o any) Type {
	switch v := o.(type) {
	case string:
		return STRING_TYPE
	case bool:
		return BOOLEAN_TYPE
	case int:
		_ = v
		return LONG_TYPE
	case int64:
		return LONG_TYPE
	case nil:
		return ANY_TYPE
	default:
		return resolveCompositeType(v)
	}
}

func resolveListType(list []any) Type {
	if len(list) == 0 || list[0] == nil {
		return ANY_TYPE
	}
	firstType := ResolveTypeOfObject(list[0])
	for i := 1; i < len(list); i++ {
		if list[i] == nil || !ResolveTypeOfObject(list[i]).Equals(firstType) {
			return ANY_TYPE
		}
	}
	return ListOf(firstType)
}

func resolveCompositeType(o any) Type {
	value := reflect.ValueOf(o)
	if !value.IsValid() {
		return ANY_TYPE
	}

	switch value.Kind() {
	case reflect.Slice, reflect.Array:
		if value.Len() == 0 {
			return ANY_TYPE
		}
		if value.Type().Elem().Kind() == reflect.Interface {
			return ANY_TYPE
		}
		firstType := ResolveTypeOfObject(value.Index(0).Interface())
		for i := 1; i < value.Len(); i++ {
			if !ResolveTypeOfObject(value.Index(i).Interface()).Equals(firstType) {
				return ANY_TYPE
			}
		}
		return ListOf(firstType)
	case reflect.Map:
		if value.Len() == 0 {
			return ANY_TYPE
		}
		if value.Type().Elem().Kind() == reflect.Interface {
			return MapOf(ResolveTypeOfObject(value.MapKeys()[0].Interface()), ANY_TYPE)
		}
		keyType := ResolveTypeOfObject(value.MapKeys()[0].Interface())
		valueType := ResolveTypeOfObject(value.MapIndex(value.MapKeys()[0]).Interface())
		iter := value.MapRange()
		for iter.Next() {
			if !ResolveTypeOfObject(iter.Key().Interface()).Equals(keyType) {
				keyType = ANY_TYPE
			}
			if !ResolveTypeOfObject(iter.Value().Interface()).Equals(valueType) {
				valueType = ANY_TYPE
			}
		}
		return MapOf(keyType, valueType)
	default:
		return ANY_TYPE
	}
}

type baseType struct {
	name string
}

func (t baseType) Name() string { return t.name }
func (t baseType) Equals(other Type) bool {
	return other != nil && t.name == other.Name()
}
func (t baseType) IsCastableTo(targetType Type) bool {
	if t.name == ANY_TYPE.Name() || targetType.Name() == ANY_TYPE.Name() || t.Equals(targetType) {
		return true
	}
	return false
}
