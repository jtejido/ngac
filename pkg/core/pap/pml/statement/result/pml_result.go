package result

type PMLResult struct {
	isBreak    bool
	isContinue bool
	isReturn   bool
	value      any
}

func Break() PMLResult {
	return PMLResult{isBreak: true}
}

func Continue() PMLResult {
	return PMLResult{isContinue: true}
}

func Return(value any) PMLResult {
	return PMLResult{isReturn: true, value: value}
}

func (r PMLResult) IsBreak() bool    { return r.isBreak }
func (r PMLResult) IsContinue() bool { return r.isContinue }
func (r PMLResult) IsReturn() bool   { return r.isReturn }
func (r PMLResult) Value() any       { return r.value }

func (r PMLResult) IsValue(value any) bool {
	return r.value == value
}
