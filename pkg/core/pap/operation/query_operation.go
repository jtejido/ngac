package operation

type QueryOperation struct{ Operation }

func (QueryOperation) IsQueryOperation() bool { return true }
