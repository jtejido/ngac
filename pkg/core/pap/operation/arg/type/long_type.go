package typepkg

import "fmt"

type LongType struct{ baseType }

func (t LongType) Cast(obj any) (any, error) {
	switch v := obj.(type) {
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	case int32:
		return int64(v), nil
	case uint:
		return int64(v), nil
	case uint64:
		return int64(v), nil
	default:
		return nil, fmt.Errorf("cannot convert %T to Long", obj)
	}
}
func (t LongType) Name() string { return "long" }
