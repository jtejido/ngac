package explain

import "github.com/jtejido/ngac/pkg/core/common/graph/node"

type Path struct {
	nodes []node.Node
}

func NewPath(nodes ...node.Node) Path {
	out := make([]node.Node, len(nodes))
	copy(out, nodes)
	return Path{nodes: out}
}

func NewPathFromSlice(nodes []node.Node) Path {
	out := make([]node.Node, len(nodes))
	copy(out, nodes)
	return Path{nodes: out}
}

func (p Path) Nodes() []node.Node {
	out := make([]node.Node, len(p.nodes))
	copy(out, p.nodes)
	return out
}

func (p Path) Last() node.Node {
	return p.nodes[len(p.nodes)-1]
}
