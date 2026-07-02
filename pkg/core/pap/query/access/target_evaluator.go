package access

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	papdag "github.com/jtejido/ngac/pkg/core/pap/graph/dag"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type TargetEvaluator struct {
	policyStore store.PolicyStore
}

func NewTargetEvaluator(policyStore store.PolicyStore) TargetEvaluator {
	return TargetEvaluator{policyStore: policyStore}
}

func (e TargetEvaluator) Evaluate(userDagResult UserDagResult, targetContext policyctx.TargetContext) (TargetDagResult, error) {
	targetContext, err := e.prepareTargetCtx(targetContext)
	if err != nil {
		return TargetDagResult{}, err
	}

	firstLevelDescs, userProhibitionTargets, visitedNodes, visitedProhibitionTargets, err := e.initializeEvaluationState(userDagResult, targetContext)
	if err != nil {
		return TargetDagResult{}, err
	}
	adminPrivilegesOnPCs, err := e.computePrivilegesOnPCs(userDagResult, firstLevelDescs)
	if err != nil {
		return TargetDagResult{}, err
	}

	walker := papdag.NewDepthFirstGraphWalker(e.policyStore.Graph().GetAdjacentDescendants)
	walker.WithVisitor(func(nodeID int64) error {
		if _, ok := userProhibitionTargets[nodeID]; ok {
			visitedProhibitionTargets[nodeID] = struct{}{}
		}
		nodePrivileges, ok := visitedNodes[nodeID]
		if !ok {
			nodePrivileges = map[int64]accessright.AccessRightSet{}
			visitedNodes[nodeID] = nodePrivileges
		}
		policyClasses, err := e.policyStore.Graph().GetPolicyClasses()
		if err != nil {
			return err
		}
		if containsID(policyClasses, nodeID) {
			nodePrivileges[nodeID] = adminPrivilegesOnPCs.Clone()
		} else if borderArset, ok := userDagResult.BorderTargets()[nodeID]; ok {
			for policyClassID, privileges := range nodePrivileges {
				privileges.AddAll(borderArset)
				nodePrivileges[policyClassID] = privileges
			}
		}
		return nil
	})
	walker.WithPropagator(func(descendantID, ascendantID int64) error {
		descsPrivs := visitedNodes[descendantID]
		ascsPrivs, ok := visitedNodes[ascendantID]
		if !ok {
			ascsPrivs = map[int64]accessright.AccessRightSet{}
			visitedNodes[ascendantID] = ascsPrivs
		}
		for id, descPrivs := range descsPrivs {
			ops := ascsPrivs[id]
			if ops == nil {
				ops = accessright.New()
			}
			ops.AddAll(descPrivs)
			ascsPrivs[id] = ops
		}
		return nil
	})

	targetNodes, err := targetContext.ResolveNodeIDs(e.policyStore.Graph())
	if err != nil {
		return TargetDagResult{}, err
	}
	for _, id := range targetNodes {
		if err := walker.Walk(id); err != nil {
			return TargetDagResult{}, err
		}
	}

	pcMap := map[int64]accessright.AccessRightSet{}
	for _, target := range targetNodes {
		for pc, pcArset := range visitedNodes[target] {
			if existing, ok := pcMap[pc]; ok {
				existing.AddAll(pcArset)
				pcMap[pc] = existing
			} else {
				pcMap[pc] = pcArset
			}
		}
	}
	return NewTargetDagResult(pcMap, visitedProhibitionTargets), nil
}

func (e TargetEvaluator) initializeEvaluationState(userDagResult UserDagResult, targetCtx policyctx.TargetContext) ([]int64, map[int64]struct{}, map[int64]map[int64]accessright.AccessRightSet, map[int64]struct{}, error) {
	resolvedIDs, err := targetCtx.ResolveNodeIDs(e.policyStore.Graph())
	if err != nil {
		return nil, nil, nil, nil, err
	}
	firstLevelDescs := []int64{}
	if _, ok := targetCtx.(policyctx.NodeTargetContext); ok {
		id := resolvedIDs[0]
		firstLevelDescs, err = e.policyStore.Graph().GetAdjacentDescendants(id)
		if err != nil {
			return nil, nil, nil, nil, err
		}
	} else {
		firstLevelDescs = append(firstLevelDescs, resolvedIDs...)
	}
	userProhibitionTargets := map[int64]struct{}{}
	for _, prohibition := range userDagResult.Prohibitions() {
		for id := range prohibition.Inclusions() {
			userProhibitionTargets[id] = struct{}{}
		}
		for id := range prohibition.Exclusions() {
			userProhibitionTargets[id] = struct{}{}
		}
	}
	return firstLevelDescs, userProhibitionTargets, map[int64]map[int64]accessright.AccessRightSet{}, map[int64]struct{}{}, nil
}

func (e TargetEvaluator) computePrivilegesOnPCs(userDagResult UserDagResult, firstLevelDescs []int64) (accessright.AccessRightSet, error) {
	policyClasses, err := e.policyStore.Graph().GetPolicyClasses()
	if err != nil {
		return nil, err
	}
	firstLevelDescendantPCs := []int64{}
	for _, id := range firstLevelDescs {
		if containsID(policyClasses, id) {
			firstLevelDescendantPCs = append(firstLevelDescendantPCs, id)
		}
	}
	if len(firstLevelDescendantPCs) == 0 {
		return accessright.New(), nil
	}
	adminTargetResult, err := e.Evaluate(userDagResult, policyctx.TargetNodeByID(admin.PMAdminPolicyClasses.NodeID()))
	if err != nil {
		return nil, err
	}
	resourceAccessRights, err := e.policyStore.Operations().GetResourceAccessRights()
	if err != nil {
		return nil, err
	}
	return accessright.ResolvePrivileges(userDagResult, adminTargetResult, resourceAccessRights), nil
}

func (e TargetEvaluator) prepareTargetCtx(targetContext policyctx.TargetContext) (policyctx.TargetContext, error) {
	if _, ok := targetContext.(policyctx.AnonymousTargetContext); ok {
		return targetContext, nil
	}
	nodeIDs, err := targetContext.ResolveNodeIDs(e.policyStore.Graph())
	if err != nil {
		return nil, err
	}
	targetNode, err := e.policyStore.Graph().GetNodeByID(nodeIDs[0])
	if err != nil {
		return nil, err
	}
	if targetNode.GetType() == node.PC {
		return policyctx.TargetNodeByID(admin.PMAdminPolicyClasses.NodeID()), nil
	}
	return targetContext, nil
}

func containsID(ids []int64, target int64) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}
