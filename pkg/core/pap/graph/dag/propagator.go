package dag

type Propagator func(src, dst int64) error
