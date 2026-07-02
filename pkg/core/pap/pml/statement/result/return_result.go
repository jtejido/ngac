package result

type ReturnResult struct {
	value any
}

func NewReturnResult(value any) ReturnResult {
	return ReturnResult{value: value}
}

func (r ReturnResult) Value() any {
	return r.value
}

func (r *ReturnResult) SetValue(value any) {
	r.value = value
}

func (ReturnResult) statementResult() {}
