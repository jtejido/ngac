package query

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
)

type GraphQuery interface {
	NodeLookup
	GetNodeID(name string) (int64, error)
	GetAdjacentDescendants(nodeID int64) ([]int64, error)
	GetAdjacentAscendants(nodeID int64) ([]int64, error)
	GetAssociationsWithSource(uaID int64) ([]papgraph.Association, error)
	GetAssociationsWithTarget(targetID int64) ([]papgraph.Association, error)
	GetAscendantSubgraph(nodeID int64) (subgraph.Subgraph, error)
	GetDescendantSubgraph(nodeID int64) (subgraph.Subgraph, error)
	GetAttributeDescendants(nodeID int64) ([]int64, error)
	GetPolicyClassDescendants(nodeID int64) ([]int64, error)
	IsAscendant(ascendantID, descendantID int64) (bool, error)
	IsDescendant(ascendantID, descendantID int64) (bool, error)
	NodeExistsByID(id int64) (bool, error)
	NodeExistsByName(name string) (bool, error)
	Search(typ node.NodeType, properties map[string]string) ([]*node.Node, error)
	GetPolicyClasses() ([]int64, error)
}
