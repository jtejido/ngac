package typepkg

import (
	"fmt"
	"reflect"
)

type ListType struct {
	baseType
	elementType Type
}

func ListOf(elementType Type) ListType {
	return ListType{baseType: baseType{name: "list"}, elementType: elementType}
}

func (t ListType) ElementType() Type { return t.elementType }

func (t ListType) Cast(obj any) (any, error) {
	value := reflect.ValueOf(obj)
	if !value.IsValid() {
		return nil, fmt.Errorf("cannot cast %T to List", obj)
	}
	if value.Kind() != reflect.Slice && value.Kind() != reflect.Array {
		return nil, fmt.Errorf("cannot cast %T to List", obj)
	}

	out := make([]any, 0, value.Len())
	for i := 0; i < value.Len(); i++ {
		cast, err := t.elementType.Cast(value.Index(i).Interface())
		if err != nil {
			return nil, err
		}
		out = append(out, cast)
	}
	return out, nil
}

func (t ListType) IsCastableTo(targetType Type) bool {
	if !t.baseType.IsCastableTo(targetType) {
		target, ok := targetType.(ListType)
		if !ok {
			return false
		}
		return t.elementType.IsCastableTo(target.ElementType())
	}
	return true
}

func (t ListType) Equals(other Type) bool {
	target, ok := other.(ListType)
	return ok && t.elementType.Equals(target.elementType)
}

func (t ListType) Name() string { return "list[" + t.elementType.Name() + "]" }
