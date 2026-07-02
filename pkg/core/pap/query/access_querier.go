package query

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	papdag "github.com/jtejido/ngac/pkg/core/pap/graph/dag"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query/access"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	explainmodel "github.com/jtejido/ngac/pkg/core/pap/query/model/explain"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type AccessQuerier struct {
	Querier
}

func NewAccessQuerier(policyStore store.PolicyStore) AccessQuerier {
	return AccessQuerier{Querier: NewQuerier(policyStore)}
}

func (q AccessQuerier) Self(userCtx policyctx.UserContext) SelfAccessQuery {
	return NewSelfAccessQuerier(q, userCtx)
}

func (q AccessQuerier) ComputePrivileges(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error) {
	userDagResults, err := q.evaluateUser(userCtx)
	if err != nil {
		return nil, err
	}
	return q.computePrivileges(userDagResults, targetCtx)
}

func (q AccessQuerier) ComputePrivilegesForTargets(userCtx policyctx.UserContext, targetCtxs []policyctx.TargetContext) ([]accessright.AccessRightSet, error) {
	out := make([]accessright.AccessRightSet, 0, len(targetCtxs))
	for _, targetCtx := range targetCtxs {
		privs, err := q.ComputePrivileges(userCtx, targetCtx)
		if err != nil {
			return nil, err
		}
		out = append(out, privs)
	}
	return out, nil
}

func (q AccessQuerier) ComputeDeniedPrivileges(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error) {
	userDagResults, err := q.evaluateUser(userCtx)
	if err != nil {
		return nil, err
	}
	targetDagResult, err := access.NewTargetEvaluator(q.store).Evaluate(userDagResults, targetCtx)
	if err != nil {
		return nil, err
	}
	return accessright.ResolveDeniedAccessRights(userDagResults.Prohibitions(), targetDagResult), nil
}

func (q AccessQuerier) ComputeCapabilityList(userCtx policyctx.UserContext) (map[int64]accessright.AccessRightSet, error) {
	results := map[int64]accessright.AccessRightSet{}
	userDagResult, err := q.evaluateUser(userCtx)
	if err != nil {
		return nil, err
	}
	borderTargets := userDagResult.BorderTargets()
	if len(borderTargets) == 0 {
		return results, nil
	}

	for borderTarget := range borderTargets {
		arset, err := q.computePrivileges(userDagResult, policyctx.TargetNodeByID(borderTarget))
		if err != nil {
			return nil, err
		}
		results[borderTarget] = arset

		ascendants, err := q.getAscendants(borderTarget)
		if err != nil {
			return nil, err
		}
		for ascendant := range ascendants {
			if _, ok := results[ascendant]; ok {
				continue
			}
			arset, err = q.computePrivileges(userDagResult, policyctx.TargetNodeByID(ascendant))
			if err != nil {
				return nil, err
			}
			results[ascendant] = arset
		}
	}

	if adminArset, ok := results[admin.PMAdminPolicyClasses.NodeID()]; ok {
		pcs, err := q.store.Graph().GetPolicyClasses()
		if err != nil {
			return nil, err
		}
		for _, pc := range pcs {
			results[pc] = adminArset.Clone()
		}
	}

	return results, nil
}

func (q AccessQuerier) ComputeACL(targetCtx policyctx.TargetContext) (map[int64]accessright.AccessRightSet, error) {
	acl := map[int64]accessright.AccessRightSet{}
	users, err := q.store.Graph().Search(node.U, map[string]string{})
	if err != nil {
		return nil, err
	}
	for _, userID := range users {
		userDagResult, err := q.evaluateUser(policyctx.UserNodeByID(userID))
		if err != nil {
			return nil, err
		}
		privs, err := q.computePrivileges(userDagResult, targetCtx)
		if err != nil {
			return nil, err
		}
		acl[userID] = privs
	}
	return acl, nil
}

func (q AccessQuerier) ComputeDestinationAttributes(userCtx policyctx.UserContext) (map[int64]accessright.AccessRightSet, error) {
	userDagResult, err := q.evaluateUser(userCtx)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]accessright.AccessRightSet, len(userDagResult.BorderTargets()))
	for id, arset := range userDagResult.BorderTargets() {
		out[id] = arset.Clone()
	}
	return out, nil
}

func (q AccessQuerier) ComputeSubgraphPrivileges(userCtx policyctx.UserContext, root int64) (subgraph.SubgraphPrivileges, error) {
	userDagResult, err := q.evaluateUser(userCtx)
	if err != nil {
		return subgraph.SubgraphPrivileges{}, err
	}
	return q.computeSubgraphPrivileges(userDagResult, root)
}

func (q AccessQuerier) ComputeAdjacentAscendantPrivileges(userCtx policyctx.UserContext, root int64) (map[*node.Node]accessright.AccessRightSet, error) {
	out := map[*node.Node]accessright.AccessRightSet{}
	userDagResult, err := q.evaluateUser(userCtx)
	if err != nil {
		return nil, err
	}
	adjacentAscendants, err := q.store.Graph().GetAdjacentAscendants(root)
	if err != nil {
		return nil, err
	}
	for _, adjacentAscendant := range adjacentAscendants {
		n, err := q.store.Graph().GetNodeByID(adjacentAscendant)
		if err != nil {
			return nil, err
		}
		privs, err := q.computePrivileges(userDagResult, policyctx.TargetNodeByID(adjacentAscendant))
		if err != nil {
			return nil, err
		}
		out[n] = privs
	}
	return out, nil
}

func (q AccessQuerier) ComputeAdjacentDescendantPrivileges(userCtx policyctx.UserContext, root int64) (map[*node.Node]accessright.AccessRightSet, error) {
	out := map[*node.Node]accessright.AccessRightSet{}
	userDagResult, err := q.evaluateUser(userCtx)
	if err != nil {
		return nil, err
	}
	adjacentDescendants, err := q.store.Graph().GetAdjacentDescendants(root)
	if err != nil {
		return nil, err
	}
	for _, adjacentDescendant := range adjacentDescendants {
		n, err := q.store.Graph().GetNodeByID(adjacentDescendant)
		if err != nil {
			return nil, err
		}
		privs, err := q.computePrivileges(userDagResult, policyctx.TargetNodeByID(adjacentDescendant))
		if err != nil {
			return nil, err
		}
		out[n] = privs
	}
	return out, nil
}

func (q AccessQuerier) Explain(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext) (explainmodel.Explain, error) {
	return access.NewExplainer(q.store).Explain(userCtx, targetCtx)
}

func (q AccessQuerier) ComputePersonalObjectSystem(userCtx policyctx.UserContext) (map[*node.Node]accessright.AccessRightSet, error) {
	pos := map[int64]accessright.AccessRightSet{}
	userDagResult, err := q.evaluateUser(userCtx)
	if err != nil {
		return nil, err
	}
	pcs, err := q.store.Graph().GetPolicyClasses()
	if err != nil {
		return nil, err
	}
	for _, pc := range pcs {
		walker := papdag.NewBreadthFirstGraphWalker(q.store.Graph().GetAdjacentAscendants)
		walker.WithVisitor(func(n int64) error {
			privs, err := q.computePrivileges(userDagResult, policyctx.TargetNodeByID(n))
			if err != nil {
				return err
			}
			if !privs.IsEmpty() {
				pos[n] = privs
			}
			return nil
		})
		walker.WithSinglePathShortCircuit(func(id int64) (bool, error) {
			_, ok := pos[id]
			return ok, nil
		})
		if err := walker.Walk(pc); err != nil {
			return nil, err
		}
	}

	out := make(map[*node.Node]accessright.AccessRightSet, len(pos))
	for id, privs := range pos {
		n, err := q.store.Graph().GetNodeByID(id)
		if err != nil {
			return nil, err
		}
		out[n] = privs
	}
	return out, nil
}

func (q AccessQuerier) ComputeRequiredAttributeSets(targetCtx policyctx.TargetContext, privileges accessright.AccessRightSet) (map[int64]map[int64]struct{}, error) {
	result := map[int64]map[int64]struct{}{}
	nodeToPCs := map[int64]map[int64]struct{}{}
	visitedNodes := map[int64]struct{}{}

	policyClasses, err := q.store.Graph().GetPolicyClasses()
	if err != nil {
		return nil, err
	}
	policyClassSet := make(map[int64]struct{}, len(policyClasses))
	for _, pc := range policyClasses {
		policyClassSet[pc] = struct{}{}
	}

	resolvedTargets, err := targetCtx.ResolveNodeIDs(q.store.Graph())
	if err != nil {
		return nil, err
	}
	walker := papdag.NewDepthFirstGraphWalker(q.store.Graph().GetAdjacentDescendants)
	walker.WithVisitor(func(nodeID int64) error {
		visitedNodes[nodeID] = struct{}{}
		if _, ok := policyClassSet[nodeID]; ok {
			nodeToPCs[nodeID] = map[int64]struct{}{nodeID: {}}
		}
		return nil
	})
	walker.WithPropagator(func(parent, child int64) error {
		parentPCs := nodeToPCs[parent]
		if len(parentPCs) == 0 {
			return nil
		}
		if _, ok := nodeToPCs[child]; !ok {
			nodeToPCs[child] = map[int64]struct{}{}
		}
		for pc := range parentPCs {
			nodeToPCs[child][pc] = struct{}{}
		}
		return nil
	})
	for _, id := range resolvedTargets {
		if err := walker.Walk(id); err != nil {
			return nil, err
		}
	}

	for nodeID := range visitedNodes {
		pcs := nodeToPCs[nodeID]
		if len(pcs) == 0 {
			continue
		}
		associations, err := q.store.Graph().GetAssociationsWithTarget(nodeID)
		if err != nil {
			return nil, err
		}
		for _, assoc := range associations {
			overlap := assoc.AccessRightSet().Clone()
			overlap.RetainAll(privileges)
			if overlap.IsEmpty() {
				continue
			}
			ua := assoc.Source()
			for pc := range pcs {
				if _, ok := result[pc]; !ok {
					result[pc] = map[int64]struct{}{}
				}
				result[pc][ua] = struct{}{}
			}
		}
	}

	allUAs := map[int64]struct{}{}
	for _, uas := range result {
		for ua := range uas {
			allUAs[ua] = struct{}{}
		}
	}

	targetDagResult := access.NewTargetDagResult(map[int64]accessright.AccessRightSet{}, visitedNodes)
	prohibitedUAs := map[int64]struct{}{}
	for ua := range allUAs {
		prohibitions, err := q.store.Prohibitions().GetNodeProhibitions(ua)
		if err != nil {
			return nil, err
		}
		if len(prohibitions) == 0 {
			continue
		}
		prohibitionLikes := make([]accessright.ProhibitionLike, 0, len(prohibitions))
		for i := range prohibitions {
			cp := prohibitions[i]
			prohibitionLikes = append(prohibitionLikes, &cp)
		}
		denied := accessright.ResolveDeniedAccessRights(prohibitionLikes, targetDagResult)
		denied.RetainAll(privileges)
		if !denied.IsEmpty() {
			prohibitedUAs[ua] = struct{}{}
		}
	}

	if len(prohibitedUAs) > 0 {
		for _, uas := range result {
			for ua := range prohibitedUAs {
				delete(uas, ua)
			}
		}
	}

	return result, nil
}

func (q AccessQuerier) evaluateUser(userCtx policyctx.UserContext) (access.UserDagResult, error) {
	return access.NewUserEvaluator(q.store).Evaluate(userCtx)
}

func (q AccessQuerier) getAscendants(vNode int64) (map[int64]struct{}, error) {
	ret := map[int64]struct{}{}
	ascendants, err := q.store.Graph().GetAdjacentAscendants(vNode)
	if err != nil {
		return nil, err
	}
	for _, ascendant := range ascendants {
		ret[ascendant] = struct{}{}
		more, err := q.getAscendants(ascendant)
		if err != nil {
			return nil, err
		}
		for id := range more {
			ret[id] = struct{}{}
		}
	}
	return ret, nil
}

func (q AccessQuerier) computeSubgraphPrivileges(userDagResult access.UserDagResult, root int64) (subgraph.SubgraphPrivileges, error) {
	subgraphs := []subgraph.SubgraphPrivileges{}
	adjacentAscendants, err := q.store.Graph().GetAdjacentAscendants(root)
	if err != nil {
		return subgraph.SubgraphPrivileges{}, err
	}
	for _, adjacent := range adjacentAscendants {
		sg, err := q.computeSubgraphPrivileges(userDagResult, adjacent)
		if err != nil {
			return subgraph.SubgraphPrivileges{}, err
		}
		subgraphs = append(subgraphs, sg)
	}

	n, err := q.store.Graph().GetNodeByID(root)
	if err != nil {
		return subgraph.SubgraphPrivileges{}, err
	}
	privs, err := q.computePrivileges(userDagResult, policyctx.TargetNodeByID(root))
	if err != nil {
		return subgraph.SubgraphPrivileges{}, err
	}
	return subgraph.NewSubgraphPrivileges(n, privs, subgraphs), nil
}

func (q AccessQuerier) computePrivileges(userDagResult access.UserDagResult, targetCtx policyctx.TargetContext) (accessright.AccessRightSet, error) {
	targetDagResult, err := access.NewTargetEvaluator(q.store).Evaluate(userDagResult, targetCtx)
	if err != nil {
		return nil, err
	}
	resourceAccessRights, err := q.store.Operations().GetResourceAccessRights()
	if err != nil {
		return nil, err
	}
	return accessright.ResolvePrivileges(userDagResult, targetDagResult, resourceAccessRights), nil
}
