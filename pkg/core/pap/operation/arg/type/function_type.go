package typepkg

type FunctionType struct{ baseType }

func (t FunctionType) Cast(obj any) (any, error) { return obj, nil }
func (t FunctionType) Name() string              { return "function" }
