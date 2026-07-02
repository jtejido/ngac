package query

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
)

type SelfAccessQuery interface {
	ComputePrivileges(targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error)
	ComputePrivilegesForTargets(targetCtxs []policyctx.TargetContext) ([]accessright.AccessRightSet, error)
	ComputeDeniedPrivileges(targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error)
	ComputeSubgraphPrivileges(root int64) (subgraph.SubgraphPrivileges, error)
	ComputeAdjacentAscendantPrivileges(root int64) (map[*node.Node]accessright.AccessRightSet, error)
	ComputeAdjacentDescendantPrivileges(root int64) (map[*node.Node]accessright.AccessRightSet, error)
	ComputePersonalObjectSystem() (map[*node.Node]accessright.AccessRightSet, error)
	ComputeRequiredAttributeSets(targetCtx policyctx.TargetContext, privileges accessright.AccessRightSet) (map[int64]map[int64]struct{}, error)
	ComputeCapabilityList() (map[int64]accessright.AccessRightSet, error)
}
