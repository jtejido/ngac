package typepkg

import "fmt"

type StringType struct{ baseType }

func (t StringType) Cast(obj any) (any, error) {
	if obj == nil {
		return nil, fmt.Errorf("object cannot be nil")
	}
	return fmt.Sprint(obj), nil
}
func (t StringType) Name() string { return "string" }
