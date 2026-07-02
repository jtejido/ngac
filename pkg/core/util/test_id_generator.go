package util

import (
	"hash/fnv"

	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/id"
)

var _ id.IDGenerator = TestIDGenerator{}

type TestIDGenerator struct{}

func (TestIDGenerator) GenerateID(name string, _ node.NodeType) int64 {
	return ID(name)
}

func ID(name string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(name))
	return int64(h.Sum64())
}

func IDs(names ...string) []int64 {
	ids := make([]int64, 0, len(names))
	for _, name := range names {
		ids = append(ids, ID(name))
	}
	return ids
}
