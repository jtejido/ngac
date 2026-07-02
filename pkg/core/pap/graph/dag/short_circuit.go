package dag

type ShortCircuit func(nodeID int64) (bool, error)
