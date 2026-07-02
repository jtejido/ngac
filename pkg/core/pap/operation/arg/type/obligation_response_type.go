package typepkg

type ObligationResponseType struct{ baseType }

func (t ObligationResponseType) Cast(obj any) (any, error) { return obj, nil }
func (t ObligationResponseType) Name() string              { return "obligation_response" }
