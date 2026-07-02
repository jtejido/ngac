package explain

import "github.com/jtejido/ngac/pkg/core/common/graph/node"

type ExplainNode struct {
	node         node.Node
	associations []ExplainAssociation
}

func NewExplainNode(n node.Node, associations []ExplainAssociation) ExplainNode {
	out := make([]ExplainAssociation, len(associations))
	copy(out, associations)
	return ExplainNode{node: n, associations: out}
}

func (e ExplainNode) Node() node.Node { return e.node }

func (e ExplainNode) Associations() []ExplainAssociation {
	out := make([]ExplainAssociation, len(e.associations))
	copy(out, e.associations)
	return out
}
