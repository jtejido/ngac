package typepkg

type ResourceOperationType struct{ baseType }

func (t ResourceOperationType) Cast(obj any) (any, error) { return obj, nil }
func (t ResourceOperationType) Name() string              { return "resource_operation" }
