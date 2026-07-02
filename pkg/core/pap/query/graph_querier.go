package query

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type GraphQuerier struct {
	Querier
}

func NewGraphQuerier(policyStore store.PolicyStore) GraphQuerier {
	return GraphQuerier{Querier: NewQuerier(policyStore)}
}

func (q GraphQuerier) GetNodeByName(name string) (*node.Node, error) {
	if err := q.checkNodeExistsByName(name); err != nil {
		return nil, err
	}
	return q.store.Graph().GetNodeByName(name)
}

func (q GraphQuerier) GetNodeByID(id int64) (*node.Node, error) {
	if err := q.checkNodeExistsByID(id); err != nil {
		return nil, err
	}
	return q.store.Graph().GetNodeByID(id)
}

func (q GraphQuerier) GetNodeID(name string) (int64, error) {
	n, err := q.GetNodeByName(name)
	if err != nil {
		return 0, err
	}
	return n.GetID(), nil
}

func (q GraphQuerier) GetAdjacentDescendants(nodeID int64) ([]int64, error) {
	if err := q.checkNodeExistsByID(nodeID); err != nil {
		return nil, err
	}
	return q.store.Graph().GetAdjacentDescendants(nodeID)
}

func (q GraphQuerier) GetAdjacentAscendants(nodeID int64) ([]int64, error) {
	if err := q.checkNodeExistsByID(nodeID); err != nil {
		return nil, err
	}
	return q.store.Graph().GetAdjacentAscendants(nodeID)
}

func (q GraphQuerier) GetAssociationsWithSource(uaID int64) ([]papgraph.Association, error) {
	if err := q.checkNodeExistsByID(uaID); err != nil {
		return nil, err
	}
	return q.store.Graph().GetAssociationsWithSource(uaID)
}

func (q GraphQuerier) GetAssociationsWithTarget(targetID int64) ([]papgraph.Association, error) {
	if err := q.checkNodeExistsByID(targetID); err != nil {
		return nil, err
	}
	return q.store.Graph().GetAssociationsWithTarget(targetID)
}

func (q GraphQuerier) GetAscendantSubgraph(nodeID int64) (subgraph.Subgraph, error) {
	if err := q.checkNodeExistsByID(nodeID); err != nil {
		return subgraph.Subgraph{}, err
	}
	return q.store.Graph().GetAscendantSubgraph(nodeID)
}

func (q GraphQuerier) GetDescendantSubgraph(nodeID int64) (subgraph.Subgraph, error) {
	if err := q.checkNodeExistsByID(nodeID); err != nil {
		return subgraph.Subgraph{}, err
	}
	return q.store.Graph().GetDescendantSubgraph(nodeID)
}

func (q GraphQuerier) GetAttributeDescendants(nodeID int64) ([]int64, error) {
	if err := q.checkNodeExistsByID(nodeID); err != nil {
		return nil, err
	}
	return q.store.Graph().GetAttributeDescendants(nodeID)
}

func (q GraphQuerier) GetPolicyClassDescendants(nodeID int64) ([]int64, error) {
	if err := q.checkNodeExistsByID(nodeID); err != nil {
		return nil, err
	}
	return q.store.Graph().GetPolicyClassDescendants(nodeID)
}

func (q GraphQuerier) IsAscendant(ascendantID, descendantID int64) (bool, error) {
	if err := q.checkNodeExistsByID(ascendantID); err != nil {
		return false, err
	}
	if err := q.checkNodeExistsByID(descendantID); err != nil {
		return false, err
	}
	return q.store.Graph().IsAscendant(ascendantID, descendantID)
}

func (q GraphQuerier) IsDescendant(ascendantID, descendantID int64) (bool, error) {
	if err := q.checkNodeExistsByID(ascendantID); err != nil {
		return false, err
	}
	if err := q.checkNodeExistsByID(descendantID); err != nil {
		return false, err
	}
	return q.store.Graph().IsDescendant(ascendantID, descendantID)
}

func (q GraphQuerier) NodeExistsByID(id int64) (bool, error) {
	return q.store.Graph().NodeExistsByID(id)
}

func (q GraphQuerier) NodeExistsByName(name string) (bool, error) {
	return q.store.Graph().NodeExistsByName(name)
}

func (q GraphQuerier) Search(typ node.NodeType, properties map[string]string) ([]*node.Node, error) {
	ids, err := q.store.Graph().Search(typ, properties)
	if err != nil {
		return nil, err
	}
	nodes := make([]*node.Node, 0, len(ids))
	for _, id := range ids {
		n, err := q.store.Graph().GetNodeByID(id)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

func (q GraphQuerier) GetPolicyClasses() ([]int64, error) {
	return q.store.Graph().GetPolicyClasses()
}

func (q GraphQuerier) checkNodeExistsByID(id int64) error {
	exists, err := q.store.Graph().NodeExistsByID(id)
	if err != nil {
		return err
	}
	if !exists {
		return exception.NewNodeDoesNotExistExceptionByID(id)
	}
	return nil
}

func (q GraphQuerier) checkNodeExistsByName(name string) error {
	exists, err := q.store.Graph().NodeExistsByName(name)
	if err != nil {
		return err
	}
	if !exists {
		return exception.NewNodeDoesNotExistException(name)
	}
	return nil
}
