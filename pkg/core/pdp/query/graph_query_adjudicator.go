package query

import (
	"errors"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
	"github.com/jtejido/ngac/pkg/core/pdp/adjudication"
	pdpunauth "github.com/jtejido/ngac/pkg/core/pdp/unauthorized"
)

type GraphQueryAdjudicator struct {
	adjudication.Adjudicator
}

func NewGraphQueryAdjudicator(pap adjudication.PolicyQueryProvider, userCtx policyctx.UserContext) GraphQueryAdjudicator {
	return GraphQueryAdjudicator{Adjudicator: adjudication.NewAdjudicator(pap, userCtx)}
}

func (g GraphQueryAdjudicator) NodeExistsByID(id int64) (bool, error) {
	exists, err := g.PolicyQuery().Graph().NodeExistsByID(id)
	if err != nil || !exists {
		return exists, err
	}
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(id)); err != nil {
		return false, err
	}
	return true, nil
}

func (g GraphQueryAdjudicator) NodeExistsByName(name string) (bool, error) {
	n, err := g.PolicyQuery().Graph().GetNodeByName(name)
	if err != nil {
		var notFound *exception.NodeDoesNotExistException
		if errors.As(err, &notFound) {
			return false, nil
		}
		return false, err
	}
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(n.GetID())); err != nil {
		return false, err
	}
	return true, nil
}

func (g GraphQueryAdjudicator) GetNodeByName(name string) (*node.Node, error) {
	n, err := g.PolicyQuery().Graph().GetNodeByName(name)
	if err != nil {
		return nil, err
	}
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(n.GetID())); err != nil {
		return nil, err
	}
	return n, nil
}

func (g GraphQueryAdjudicator) GetNodeByID(id int64) (*node.Node, error) {
	n, err := g.PolicyQuery().Graph().GetNodeByID(id)
	if err != nil {
		return nil, err
	}
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(id)); err != nil {
		return nil, err
	}
	return n, nil
}

func (g GraphQueryAdjudicator) GetNodeID(name string) (int64, error) {
	n, err := g.GetNodeByName(name)
	if err != nil {
		return 0, err
	}
	return n.GetID(), nil
}

func (g GraphQueryAdjudicator) Search(typ node.NodeType, properties map[string]string) ([]*node.Node, error) {
	results, err := g.PolicyQuery().Graph().Search(typ, properties)
	if err != nil {
		return nil, err
	}
	filtered := make([]*node.Node, 0, len(results))
	for _, n := range results {
		if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(n.GetID())); err != nil {
			var unauthorized *pdpunauth.UnauthorizedException
			if errors.As(err, &unauthorized) {
				continue
			}
			return nil, err
		}
		filtered = append(filtered, n)
	}
	return filtered, nil
}

func (g GraphQueryAdjudicator) GetPolicyClasses() ([]int64, error) {
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(admin.PMAdminPolicyClasses.NodeID()), accessright.AdminGraphPolicyClassList); err != nil {
		return nil, err
	}
	return g.PolicyQuery().Graph().GetPolicyClasses()
}

func (g GraphQueryAdjudicator) GetAdjacentDescendants(nodeID int64) ([]int64, error) {
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(nodeID), accessright.AdminGraphAssignmentList); err != nil {
		return nil, err
	}
	nodes, err := g.PolicyQuery().Graph().GetAdjacentDescendants(nodeID)
	if err != nil {
		return nil, err
	}
	return g.filterNodeIDs(nodes, accessright.AdminGraphAssignmentList)
}

func (g GraphQueryAdjudicator) GetAdjacentAscendants(nodeID int64) ([]int64, error) {
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(nodeID), accessright.AdminGraphAssignmentList); err != nil {
		return nil, err
	}
	nodes, err := g.PolicyQuery().Graph().GetAdjacentAscendants(nodeID)
	if err != nil {
		return nil, err
	}
	return g.filterNodeIDs(nodes, accessright.AdminGraphAssignmentList)
}

func (g GraphQueryAdjudicator) GetAssociationsWithSource(uaID int64) ([]papgraph.Association, error) {
	associations, err := g.PolicyQuery().Graph().GetAssociationsWithSource(uaID)
	if err != nil {
		return nil, err
	}
	return g.filterAssociations(associations)
}

func (g GraphQueryAdjudicator) GetAssociationsWithTarget(targetID int64) ([]papgraph.Association, error) {
	associations, err := g.PolicyQuery().Graph().GetAssociationsWithTarget(targetID)
	if err != nil {
		return nil, err
	}
	return g.filterAssociations(associations)
}

func (g GraphQueryAdjudicator) GetAscendantSubgraph(nodeID int64) (subgraph.Subgraph, error) {
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(nodeID), accessright.AdminGraphSubgraphList); err != nil {
		return subgraph.Subgraph{}, err
	}
	return g.PolicyQuery().Graph().GetAscendantSubgraph(nodeID)
}

func (g GraphQueryAdjudicator) GetDescendantSubgraph(nodeID int64) (subgraph.Subgraph, error) {
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(nodeID), accessright.AdminGraphSubgraphList); err != nil {
		return subgraph.Subgraph{}, err
	}
	return g.PolicyQuery().Graph().GetDescendantSubgraph(nodeID)
}

func (g GraphQueryAdjudicator) GetAttributeDescendants(nodeID int64) ([]int64, error) {
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(nodeID), accessright.AdminGraphAssignmentList); err != nil {
		return nil, err
	}
	nodes, err := g.PolicyQuery().Graph().GetAttributeDescendants(nodeID)
	if err != nil {
		return nil, err
	}
	return g.filterNodeIDs(nodes, accessright.AdminGraphAssignmentList)
}

func (g GraphQueryAdjudicator) GetPolicyClassDescendants(nodeID int64) ([]int64, error) {
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(nodeID), accessright.AdminGraphAssignmentList); err != nil {
		return nil, err
	}
	nodes, err := g.PolicyQuery().Graph().GetPolicyClassDescendants(nodeID)
	if err != nil {
		return nil, err
	}
	return g.filterNodeIDs(nodes, accessright.AdminGraphAssignmentList)
}

func (g GraphQueryAdjudicator) IsAscendant(ascendantID, descendantID int64) (bool, error) {
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(ascendantID), accessright.AdminGraphAssignmentList); err != nil {
		return false, err
	}
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(descendantID), accessright.AdminGraphAssignmentList); err != nil {
		return false, err
	}
	return g.PolicyQuery().Graph().IsAscendant(ascendantID, descendantID)
}

func (g GraphQueryAdjudicator) IsDescendant(ascendantID, descendantID int64) (bool, error) {
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(ascendantID), accessright.AdminGraphAssignmentList); err != nil {
		return false, err
	}
	if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(descendantID), accessright.AdminGraphAssignmentList); err != nil {
		return false, err
	}
	return g.PolicyQuery().Graph().IsDescendant(ascendantID, descendantID)
}

func (g GraphQueryAdjudicator) filterAssociations(associations []papgraph.Association) ([]papgraph.Association, error) {
	filtered := make([]papgraph.Association, 0, len(associations))
	for _, association := range associations {
		if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(association.Source()), accessright.AdminGraphAssociationList); err != nil {
			var unauthorized *pdpunauth.UnauthorizedException
			if errors.As(err, &unauthorized) {
				continue
			}
			return nil, err
		}
		if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(association.Target()), accessright.AdminGraphAssociationList); err != nil {
			var unauthorized *pdpunauth.UnauthorizedException
			if errors.As(err, &unauthorized) {
				continue
			}
			return nil, err
		}
		filtered = append(filtered, association)
	}
	return filtered, nil
}

func (g GraphQueryAdjudicator) filterNodeIDs(ids []int64, ar accessright.AdminAccessRight) ([]int64, error) {
	filtered := make([]int64, 0, len(ids))
	for _, id := range ids {
		if err := g.Check(g.UserContext(), policyctx.TargetNodeByID(id), ar); err != nil {
			var unauthorized *pdpunauth.UnauthorizedException
			if errors.As(err, &unauthorized) {
				continue
			}
			return nil, err
		}
		filtered = append(filtered, id)
	}
	return filtered, nil
}
