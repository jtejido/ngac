package dag

func NoopShortCircuit(_ int64) (bool, error) { return false, nil }
