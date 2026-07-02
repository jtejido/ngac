package dag

type AdjacencyRetriever func(nodeID int64) ([]int64, error)
