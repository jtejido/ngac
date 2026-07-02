package dag

type SinglePathShortCircuit struct {
	shortCircuit ShortCircuit
}

func NewSinglePathShortCircuit(shortCircuit ShortCircuit) *SinglePathShortCircuit {
	if shortCircuit == nil {
		shortCircuit = NoopShortCircuit
	}
	return &SinglePathShortCircuit{shortCircuit: shortCircuit}
}

func (s SinglePathShortCircuit) Evaluate(nodeID int64) (bool, error) {
	return s.shortCircuit(nodeID)
}
