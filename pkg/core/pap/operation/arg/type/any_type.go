package typepkg

type AnyType struct{ baseType }

func (t AnyType) Cast(obj any) (any, error) { return obj, nil }
func (t AnyType) CastTo(obj any, targetType Type) (any, error) {
	if obj == nil {
		return nil, nil
	}
	return targetType.Cast(obj)
}
func (t AnyType) Name() string { return "any" }
