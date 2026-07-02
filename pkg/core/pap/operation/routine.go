package operation

type Routine struct{ Operation }

func (Routine) IsRoutine() bool { return true }
