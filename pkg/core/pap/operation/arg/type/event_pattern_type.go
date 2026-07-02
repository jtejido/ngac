package typepkg

type EventPatternType struct{ baseType }

func (t EventPatternType) Cast(obj any) (any, error) { return obj, nil }
func (t EventPatternType) Name() string              { return "event_pattern" }
