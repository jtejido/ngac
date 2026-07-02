package typepkg

type VoidType struct{ baseType }

func (t VoidType) Cast(obj any) (any, error) { return nil, nil }
func (t VoidType) Name() string              { return "void" }
