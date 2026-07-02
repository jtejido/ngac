package query

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	explainmodel "github.com/jtejido/ngac/pkg/core/pap/query/model/explain"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
)

type AccessQuery interface {
	Self(userCtx policyctx.UserContext) SelfAccessQuery
	ComputePrivileges(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error)
	ComputePrivilegesForTargets(userCtx policyctx.UserContext, targetCtxs []policyctx.TargetContext) ([]accessright.AccessRightSet, error)
	ComputeDeniedPrivileges(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error)
	ComputeCapabilityList(userCtx policyctx.UserContext) (map[int64]accessright.AccessRightSet, error)
	ComputeACL(targetCtx policyctx.TargetContext) (map[int64]accessright.AccessRightSet, error)
	ComputeDestinationAttributes(userCtx policyctx.UserContext) (map[int64]accessright.AccessRightSet, error)
	ComputeSubgraphPrivileges(userCtx policyctx.UserContext, root int64) (subgraph.SubgraphPrivileges, error)
	ComputeAdjacentAscendantPrivileges(userCtx policyctx.UserContext, root int64) (map[*node.Node]accessright.AccessRightSet, error)
	ComputeAdjacentDescendantPrivileges(userCtx policyctx.UserContext, root int64) (map[*node.Node]accessright.AccessRightSet, error)
	Explain(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext) (explainmodel.Explain, error)
	ComputePersonalObjectSystem(userCtx policyctx.UserContext) (map[*node.Node]accessright.AccessRightSet, error)
	ComputeRequiredAttributeSets(targetCtx policyctx.TargetContext, privileges accessright.AccessRightSet) (map[int64]map[int64]struct{}, error)
}
