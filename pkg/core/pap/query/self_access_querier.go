package query

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
)

type SelfAccessQuerier struct {
	accessQuery AccessQuerier
	userCtx     policyctx.UserContext
}

func NewSelfAccessQuerier(accessQuery AccessQuerier, userCtx policyctx.UserContext) SelfAccessQuerier {
	return SelfAccessQuerier{accessQuery: accessQuery, userCtx: userCtx}
}

func (q SelfAccessQuerier) ComputePrivileges(targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error) {
	return q.accessQuery.ComputePrivileges(q.userCtx, targetCtx)
}

func (q SelfAccessQuerier) ComputePrivilegesForTargets(targetCtxs []policyctx.TargetContext) ([]accessright.AccessRightSet, error) {
	return q.accessQuery.ComputePrivilegesForTargets(q.userCtx, targetCtxs)
}

func (q SelfAccessQuerier) ComputeDeniedPrivileges(targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error) {
	return q.accessQuery.ComputeDeniedPrivileges(q.userCtx, targetCtx)
}

func (q SelfAccessQuerier) ComputeSubgraphPrivileges(root int64) (subgraph.SubgraphPrivileges, error) {
	return q.accessQuery.ComputeSubgraphPrivileges(q.userCtx, root)
}

func (q SelfAccessQuerier) ComputeAdjacentAscendantPrivileges(root int64) (map[*node.Node]accessright.AccessRightSet, error) {
	return q.accessQuery.ComputeAdjacentAscendantPrivileges(q.userCtx, root)
}

func (q SelfAccessQuerier) ComputeAdjacentDescendantPrivileges(root int64) (map[*node.Node]accessright.AccessRightSet, error) {
	return q.accessQuery.ComputeAdjacentDescendantPrivileges(q.userCtx, root)
}

func (q SelfAccessQuerier) ComputePersonalObjectSystem() (map[*node.Node]accessright.AccessRightSet, error) {
	return q.accessQuery.ComputePersonalObjectSystem(q.userCtx)
}

func (q SelfAccessQuerier) ComputeRequiredAttributeSets(targetCtx policyctx.TargetContext, privileges accessright.AccessRightSet) (map[int64]map[int64]struct{}, error) {
	return q.accessQuery.ComputeRequiredAttributeSets(targetCtx, privileges)
}

func (q SelfAccessQuerier) ComputeCapabilityList() (map[int64]accessright.AccessRightSet, error) {
	return q.accessQuery.ComputeCapabilityList(q.userCtx)
}
