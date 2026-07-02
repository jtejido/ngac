package subgraph

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type SubgraphPrivileges struct {
	node       *node.Node
	privileges accessright.AccessRightSet
	ascendants []SubgraphPrivileges
}

func NewSubgraphPrivileges(n *node.Node, privileges accessright.AccessRightSet, ascendants []SubgraphPrivileges) SubgraphPrivileges {
	if privileges == nil {
		privileges = accessright.New()
	}
	if ascendants == nil {
		ascendants = []SubgraphPrivileges{}
	}
	return SubgraphPrivileges{
		node:       n,
		privileges: privileges.Clone(),
		ascendants: append([]SubgraphPrivileges{}, ascendants...),
	}
}

func (s SubgraphPrivileges) Node() *node.Node { return s.node }

func (s SubgraphPrivileges) Privileges() accessright.AccessRightSet {
	return s.privileges.Clone()
}

func (s SubgraphPrivileges) Ascendants() []SubgraphPrivileges {
	return append([]SubgraphPrivileges{}, s.ascendants...)
}
