package query

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	papquery "github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
)

type SelfAccessQueryAdjudicator struct {
	access  papquery.AccessQuery
	userCtx policyctx.UserContext
}

func NewSelfAccessQueryAdjudicator(access papquery.AccessQuery, userCtx policyctx.UserContext) SelfAccessQueryAdjudicator {
	return SelfAccessQueryAdjudicator{access: access, userCtx: userCtx}
}

func (s SelfAccessQueryAdjudicator) ComputePrivileges(targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error) {
	return s.access.Self(s.userCtx).ComputePrivileges(targetCtx)
}

func (s SelfAccessQueryAdjudicator) ComputePrivilegesForTargets(targetCtxs []policyctx.TargetContext) ([]accessright.AccessRightSet, error) {
	return s.access.Self(s.userCtx).ComputePrivilegesForTargets(targetCtxs)
}

func (s SelfAccessQueryAdjudicator) ComputeDeniedPrivileges(targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error) {
	return s.access.Self(s.userCtx).ComputeDeniedPrivileges(targetCtx)
}

func (s SelfAccessQueryAdjudicator) ComputeSubgraphPrivileges(root int64) (subgraph.SubgraphPrivileges, error) {
	return s.access.Self(s.userCtx).ComputeSubgraphPrivileges(root)
}

func (s SelfAccessQueryAdjudicator) ComputeAdjacentAscendantPrivileges(root int64) (map[*node.Node]accessright.AccessRightSet, error) {
	return s.access.Self(s.userCtx).ComputeAdjacentAscendantPrivileges(root)
}

func (s SelfAccessQueryAdjudicator) ComputeAdjacentDescendantPrivileges(root int64) (map[*node.Node]accessright.AccessRightSet, error) {
	return s.access.Self(s.userCtx).ComputeAdjacentDescendantPrivileges(root)
}

func (s SelfAccessQueryAdjudicator) ComputePersonalObjectSystem() (map[*node.Node]accessright.AccessRightSet, error) {
	return s.access.Self(s.userCtx).ComputePersonalObjectSystem()
}

func (s SelfAccessQueryAdjudicator) ComputeRequiredAttributeSets(targetCtx policyctx.TargetContext, privileges accessright.AccessRightSet) (map[int64]map[int64]struct{}, error) {
	return s.access.Self(s.userCtx).ComputeRequiredAttributeSets(targetCtx, privileges)
}

func (s SelfAccessQueryAdjudicator) ComputeCapabilityList() (map[int64]accessright.AccessRightSet, error) {
	return s.access.Self(s.userCtx).ComputeCapabilityList()
}
