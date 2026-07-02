package subgraph

import "github.com/jtejido/ngac/pkg/core/common/graph/node"

type Subgraph struct {
	node      *node.Node
	subgraphs []Subgraph
}

func NewSubgraph(n *node.Node, subgraphs []Subgraph) Subgraph {
	if subgraphs == nil {
		subgraphs = []Subgraph{}
	}
	return Subgraph{node: n, subgraphs: subgraphs}
}

func (s Subgraph) Node() *node.Node { return s.node }

func (s Subgraph) Subgraphs() []Subgraph {
	return append([]Subgraph{}, s.subgraphs...)
}
