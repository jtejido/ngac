package store

import papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"

func deleteID(ids []int64, target int64) []int64 {
	for i, id := range ids {
		if id == target {
			return append(ids[:i], ids[i+1:]...)
		}
	}
	return ids
}

func deleteAssociation(associations []papgraph.Association, source, target int64) []papgraph.Association {
	for i, assoc := range associations {
		if assoc.Source() == source && assoc.Target() == target {
			return append(associations[:i], associations[i+1:]...)
		}
	}
	return associations
}

func copyStringMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
