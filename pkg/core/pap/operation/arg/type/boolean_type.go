package typepkg

import "fmt"

type BooleanType struct{ baseType }

func (t BooleanType) Cast(obj any) (any, error) {
	v, ok := obj.(bool)
	if !ok {
		return nil, fmt.Errorf("Cannot cast %T to Boolean", obj)
	}
	return v, nil
}
func (t BooleanType) Name() string { return "boolean" }
