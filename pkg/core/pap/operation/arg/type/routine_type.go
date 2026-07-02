package typepkg

type RoutineType struct{ baseType }

func (t RoutineType) Cast(obj any) (any, error) { return obj, nil }
func (t RoutineType) Name() string              { return "routine" }
