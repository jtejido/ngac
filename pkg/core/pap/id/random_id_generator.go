package id

import (
	"crypto/rand"
	"encoding/binary"

	"github.com/jtejido/ngac/pkg/core/common/graph/node"
)

type RandomIDGenerator struct{}

func NewRandomIDGenerator() RandomIDGenerator {
	return RandomIDGenerator{}
}

func (g RandomIDGenerator) GenerateID(_ string, _ node.NodeType) int64 {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return 0
	}
	v := int64(binary.BigEndian.Uint64(buf[:]))
	if v < 0 {
		return -v
	}
	return v
}
