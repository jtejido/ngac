package query

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	papquery "github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	explainmodel "github.com/jtejido/ngac/pkg/core/pap/query/model/explain"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
	"github.com/jtejido/ngac/pkg/core/pdp/adjudication"
)

type AccessQueryAdjudicator struct {
	adjudication.Adjudicator
}

func NewAccessQueryAdjudicator(pap adjudication.PolicyQueryProvider, userCtx policyctx.UserContext) AccessQueryAdjudicator {
	return AccessQueryAdjudicator{Adjudicator: adjudication.NewAdjudicator(pap, userCtx)}
}

func (a AccessQueryAdjudicator) Self(userCtx policyctx.UserContext) papquery.SelfAccessQuery {
	return NewSelfAccessQueryAdjudicator(a.PolicyQuery().Access(), userCtx)
}

func (a AccessQueryAdjudicator) ComputePrivileges(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error) {
	if err := a.checkOnUserCtx(userCtx); err != nil {
		return nil, err
	}
	if err := a.Check(a.UserContext(), targetCtx, accessright.AdminAccessQuery); err != nil {
		return nil, err
	}
	return a.PolicyQuery().Access().ComputePrivileges(userCtx, targetCtx)
}

func (a AccessQueryAdjudicator) ComputePrivilegesForTargets(userCtx policyctx.UserContext, targetCtxs []policyctx.TargetContext) ([]accessright.AccessRightSet, error) {
	if err := a.checkOnUserCtx(userCtx); err != nil {
		return nil, err
	}
	for _, targetCtx := range targetCtxs {
		if err := a.Check(a.UserContext(), targetCtx, accessright.AdminAccessQuery); err != nil {
			return nil, err
		}
	}
	return a.PolicyQuery().Access().ComputePrivilegesForTargets(userCtx, targetCtxs)
}

func (a AccessQueryAdjudicator) ComputeDeniedPrivileges(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error) {
	if err := a.checkOnUserCtx(userCtx); err != nil {
		return nil, err
	}
	if err := a.Check(a.UserContext(), targetCtx, accessright.AdminAccessQuery); err != nil {
		return nil, err
	}
	return a.PolicyQuery().Access().ComputeDeniedPrivileges(userCtx, targetCtx)
}

func (a AccessQueryAdjudicator) ComputeCapabilityList(userCtx policyctx.UserContext) (map[int64]accessright.AccessRightSet, error) {
	if err := a.checkOnUserCtx(userCtx); err != nil {
		return nil, err
	}
	return a.PolicyQuery().Access().ComputeCapabilityList(userCtx)
}

func (a AccessQueryAdjudicator) ComputeACL(targetCtx policyctx.TargetContext) (map[int64]accessright.AccessRightSet, error) {
	if err := a.Check(a.UserContext(), targetCtx, accessright.AdminAccessQuery); err != nil {
		return nil, err
	}
	return a.PolicyQuery().Access().ComputeACL(targetCtx)
}

func (a AccessQueryAdjudicator) ComputeDestinationAttributes(userCtx policyctx.UserContext) (map[int64]accessright.AccessRightSet, error) {
	if err := a.checkOnUserCtx(userCtx); err != nil {
		return nil, err
	}
	return a.PolicyQuery().Access().ComputeDestinationAttributes(userCtx)
}

func (a AccessQueryAdjudicator) ComputeSubgraphPrivileges(userCtx policyctx.UserContext, root int64) (subgraph.SubgraphPrivileges, error) {
	if err := a.checkOnUserCtx(userCtx); err != nil {
		return subgraph.SubgraphPrivileges{}, err
	}
	if err := a.Check(a.UserContext(), policyctx.TargetNodeByID(root), accessright.AdminAccessQuery); err != nil {
		return subgraph.SubgraphPrivileges{}, err
	}
	return a.PolicyQuery().Access().ComputeSubgraphPrivileges(userCtx, root)
}

func (a AccessQueryAdjudicator) ComputeAdjacentAscendantPrivileges(userCtx policyctx.UserContext, root int64) (map[*node.Node]accessright.AccessRightSet, error) {
	if err := a.checkOnUserCtx(userCtx); err != nil {
		return nil, err
	}
	if err := a.Check(a.UserContext(), policyctx.TargetNodeByID(root), accessright.AdminAccessQuery); err != nil {
		return nil, err
	}
	return a.PolicyQuery().Access().ComputeAdjacentAscendantPrivileges(userCtx, root)
}

func (a AccessQueryAdjudicator) ComputeAdjacentDescendantPrivileges(userCtx policyctx.UserContext, root int64) (map[*node.Node]accessright.AccessRightSet, error) {
	if err := a.checkOnUserCtx(userCtx); err != nil {
		return nil, err
	}
	if err := a.Check(a.UserContext(), policyctx.TargetNodeByID(root), accessright.AdminAccessQuery); err != nil {
		return nil, err
	}
	return a.PolicyQuery().Access().ComputeAdjacentDescendantPrivileges(userCtx, root)
}

func (a AccessQueryAdjudicator) Explain(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext) (explainmodel.Explain, error) {
	if err := a.checkOnUserCtx(userCtx); err != nil {
		return explainmodel.Explain{}, err
	}
	if err := a.Check(a.UserContext(), targetCtx, accessright.AdminAccessQuery); err != nil {
		return explainmodel.Explain{}, err
	}
	return a.PolicyQuery().Access().Explain(userCtx, targetCtx)
}

func (a AccessQueryAdjudicator) ComputePersonalObjectSystem(userCtx policyctx.UserContext) (map[*node.Node]accessright.AccessRightSet, error) {
	if err := a.checkOnUserCtx(userCtx); err != nil {
		return nil, err
	}
	return a.PolicyQuery().Access().ComputePersonalObjectSystem(userCtx)
}

func (a AccessQueryAdjudicator) ComputeRequiredAttributeSets(targetCtx policyctx.TargetContext, privileges accessright.AccessRightSet) (map[int64]map[int64]struct{}, error) {
	if err := a.Check(a.UserContext(), targetCtx, accessright.AdminAccessQuery); err != nil {
		return nil, err
	}
	return a.PolicyQuery().Access().ComputeRequiredAttributeSets(targetCtx, privileges)
}

func (a AccessQueryAdjudicator) checkOnUserCtx(userCtx policyctx.UserContext) error {
	switch ctx := userCtx.(type) {
	case policyctx.NodeUserContext:
		ids, err := ctx.ResolveNodeIDs(a.PolicyQuery().Graph())
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		return a.Check(a.UserContext(), policyctx.TargetNodeByID(ids[0]), accessright.AdminAccessQuery)
	case policyctx.AnonymousUserContext:
		if ctx.AttributeIDs != nil {
			return a.Check(a.UserContext(), policyctx.AnonymousTargetByIDs(ctx.AttributeIDs), accessright.AdminAccessQuery)
		}
		return a.Check(a.UserContext(), policyctx.AnonymousTargetByNames(ctx.AttributeNames), accessright.AdminAccessQuery)
	default:
		return nil
	}
}
