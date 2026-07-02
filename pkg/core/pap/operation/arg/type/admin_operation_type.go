package typepkg

type AdminOperationType struct{ baseType }

func (t AdminOperationType) Cast(obj any) (any, error) { return obj, nil }
func (t AdminOperationType) Name() string              { return "admin_operation" }
