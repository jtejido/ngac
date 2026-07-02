package operation

type Function struct{ Operation }

func (Function) IsFunction() bool { return true }
