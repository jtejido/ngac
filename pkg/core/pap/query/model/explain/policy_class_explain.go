package explain

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type PolicyClassExplain struct {
	pc    node.Node
	arset accessright.AccessRightSet
	paths [][]ExplainNode
}

func NewPolicyClassExplain(pc node.Node, arset accessright.AccessRightSet, paths [][]ExplainNode) PolicyClassExplain {
	pathCopy := make([][]ExplainNode, len(paths))
	for i := range paths {
		pathCopy[i] = append([]ExplainNode{}, paths[i]...)
	}
	return PolicyClassExplain{
		pc:    pc,
		arset: arset.Clone(),
		paths: pathCopy,
	}
}

func (p PolicyClassExplain) PC() node.Node { return p.pc }

func (p PolicyClassExplain) ARSet() accessright.AccessRightSet { return p.arset.Clone() }

func (p PolicyClassExplain) Paths() [][]ExplainNode {
	out := make([][]ExplainNode, len(p.paths))
	for i := range p.paths {
		out[i] = append([]ExplainNode{}, p.paths[i]...)
	}
	return out
}
