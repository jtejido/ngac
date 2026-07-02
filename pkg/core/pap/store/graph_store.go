package store

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/common/tx"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
)

type GraphStore interface {
	tx.Transactional

	CreateNode(id int64, name string, typ node.NodeType) error
	DeleteNode(id int64) error
	SetNodeProperties(id int64, properties map[string]string) error
	CreateAssignment(start, end int64) error
	DeleteAssignment(start, end int64) error
	CreateAssociation(ua, target int64, arset accessright.AccessRightSet) error
	DeleteAssociation(ua, target int64) error

	GetNodeByID(id int64) (*node.Node, error)
	GetNodeByName(name string) (*node.Node, error)
	NodeExistsByID(id int64) (bool, error)
	NodeExistsByName(name string) (bool, error)
	Search(typ node.NodeType, properties map[string]string) ([]int64, error)
	GetPolicyClasses() ([]int64, error)
	GetAdjacentDescendants(id int64) ([]int64, error)
	GetAdjacentAscendants(id int64) ([]int64, error)
	GetAssociationsWithSource(uaID int64) ([]papgraph.Association, error)
	GetAssociationsWithTarget(targetID int64) ([]papgraph.Association, error)
	GetPolicyClassDescendants(id int64) ([]int64, error)
	GetAttributeDescendants(id int64) ([]int64, error)
	GetDescendantSubgraph(id int64) (subgraph.Subgraph, error)
	GetAscendantSubgraph(id int64) (subgraph.Subgraph, error)
	IsAscendant(asc, dsc int64) (bool, error)
	IsDescendant(asc, dsc int64) (bool, error)
}
