package dag

type AllPathsShortCircuit struct {
	s            bool
	shortCircuit ShortCircuit
}

func NewAllPathsShortCircuit(shortCircuit ShortCircuit) *AllPathsShortCircuit {
	if shortCircuit == nil {
		shortCircuit = NoopShortCircuit
	}
	return &AllPathsShortCircuit{shortCircuit: shortCircuit}
}

func (s *AllPathsShortCircuit) Evaluate(nodeID int64) (bool, error) {
	e, err := s.shortCircuit(nodeID)
	if err != nil {
		return false, err
	}
	if !s.s {
		s.s = e
	}
	return s.s, nil
}
