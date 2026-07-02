package context

import "github.com/jtejido/ngac/pkg/core/common/graph/node"

type NodeLookup interface {
	GetNodeByName(name string) (*node.Node, error)
	GetNodeByID(id int64) (*node.Node, error)
}

type TargetContext interface {
	ResolveNodeIDs(nodeLookup NodeLookup) ([]int64, error)
}
