package typepkg

type QueryOperationType struct{ baseType }

func (t QueryOperationType) Cast(obj any) (any, error) { return obj, nil }
func (t QueryOperationType) Name() string              { return "query_operation" }
