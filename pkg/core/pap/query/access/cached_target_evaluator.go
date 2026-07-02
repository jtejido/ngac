package access

import (
	"sort"
	"strconv"
	"strings"

	commonprohibition "github.com/jtejido/ngac/pkg/core/common/prohibition"
	papdag "github.com/jtejido/ngac/pkg/core/pap/graph/dag"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type CachedTargetEvaluator struct {
	TargetEvaluator
	cachedUserDagKey string
	cachedVisited    map[int64]map[int64]accessright.AccessRightSet
}

func NewCachedTargetEvaluator(policyStore store.PolicyStore) CachedTargetEvaluator {
	return CachedTargetEvaluator{
		TargetEvaluator: NewTargetEvaluator(policyStore),
		cachedVisited:   map[int64]map[int64]accessright.AccessRightSet{},
	}
}

func (e *CachedTargetEvaluator) Evaluate(userDagResult UserDagResult, targetContext policyctx.TargetContext) (TargetDagResult, error) {
	targetContext, err := e.prepareTargetCtx(targetContext)
	if err != nil {
		return TargetDagResult{}, err
	}

	userKey := userDagResultKey(userDagResult)
	if e.cachedUserDagKey != userKey {
		e.cachedUserDagKey = userKey
		e.cachedVisited = map[int64]map[int64]accessright.AccessRightSet{}
	}

	firstLevelDescs, userProhibitionTargets, visitedProhibitionTargets, err := e.initializeCachedEvaluationState(userDagResult, targetContext)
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
		nodePrivileges, ok := e.cachedVisited[nodeID]
		if !ok {
			nodePrivileges = map[int64]accessright.AccessRightSet{}
			e.cachedVisited[nodeID] = nodePrivileges
		}
		policyClasses, err := e.policyStore.Graph().GetPolicyClasses()
		if err != nil {
			return err
		}
		if containsID(policyClasses, nodeID) {
			nodePrivileges[nodeID] = adminPrivilegesOnPCs.Clone()
		} else if borderArset, ok := userDagResult.BorderTargets()[nodeID]; ok {
			for policyClassID, privileges := range nodePrivileges {
				if privileges == nil {
					privileges = accessright.New()
				}
				privileges.AddAll(borderArset)
				nodePrivileges[policyClassID] = privileges
			}
		}
		return nil
	})
	walker.WithPropagator(func(descendantID, ascendantID int64) error {
		descsPrivs := e.cachedVisited[descendantID]
		ascsPrivs, ok := e.cachedVisited[ascendantID]
		if !ok {
			ascsPrivs = map[int64]accessright.AccessRightSet{}
			e.cachedVisited[ascendantID] = ascsPrivs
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
		for pc, pcArset := range e.cachedVisited[target] {
			if existing, ok := pcMap[pc]; ok {
				existing.AddAll(pcArset)
				pcMap[pc] = existing
			} else {
				pcMap[pc] = pcArset.Clone()
			}
		}
	}
	return NewTargetDagResult(pcMap, cloneIDSet(visitedProhibitionTargets)), nil
}

func (e *CachedTargetEvaluator) initializeCachedEvaluationState(userDagResult UserDagResult, targetCtx policyctx.TargetContext) ([]int64, map[int64]struct{}, map[int64]struct{}, error) {
	resolvedIDs, err := targetCtx.ResolveNodeIDs(e.policyStore.Graph())
	if err != nil {
		return nil, nil, nil, err
	}
	firstLevelDescs := []int64{}
	if _, ok := targetCtx.(policyctx.NodeTargetContext); ok {
		id := resolvedIDs[0]
		firstLevelDescs, err = e.policyStore.Graph().GetAdjacentDescendants(id)
		if err != nil {
			return nil, nil, nil, err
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
	return firstLevelDescs, userProhibitionTargets, map[int64]struct{}{}, nil
}

func userDagResultKey(userDagResult UserDagResult) string {
	borderEntries := make([]string, 0, len(userDagResult.BorderTargets()))
	for id, arset := range userDagResult.BorderTargets() {
		borderEntries = append(borderEntries, strconv.FormatInt(id, 10)+":"+accessRightSetKey(arset))
	}
	sort.Strings(borderEntries)

	prohibitionEntries := make([]string, 0, len(userDagResult.Prohibitions()))
	for _, prohibition := range userDagResult.Prohibitions() {
		entry := "generic|" + accessRightSetKey(prohibition.AccessRights()) + "|" + idSetKey(prohibition.Inclusions()) + "|" + idSetKey(prohibition.Exclusions()) + "|" + strconv.FormatBool(prohibition.Conjunctive())
		switch v := prohibition.(type) {
		case *commonprohibition.NodeProhibition:
			entry = "node|" + strconv.FormatInt(v.NodeID, 10) + "|" + entry
		case *commonprohibition.ProcessProhibition:
			entry = "process|" + strconv.FormatInt(v.UserID, 10) + "|" + v.Process + "|" + entry
		case *commonprohibition.Prohibition:
			if v.NodeID != nil {
				entry = "node|" + strconv.FormatInt(*v.NodeID, 10) + "|" + entry
			} else if v.UserID != nil {
				entry = "user|" + strconv.FormatInt(*v.UserID, 10) + "|" + v.Process + "|" + entry
			}
		}
		prohibitionEntries = append(prohibitionEntries, entry)
	}
	sort.Strings(prohibitionEntries)

	return strings.Join(borderEntries, ";") + "#" + strings.Join(prohibitionEntries, ";")
}

func accessRightSetKey(arset accessright.AccessRightSet) string {
	values := make([]string, 0, len(arset))
	for value := range arset {
		values = append(values, value)
	}
	sort.Strings(values)
	return strings.Join(values, ",")
}

func idSetKey(ids map[int64]struct{}) string {
	values := make([]string, 0, len(ids))
	for id := range ids {
		values = append(values, strconv.FormatInt(id, 10))
	}
	sort.Strings(values)
	return strings.Join(values, ",")
}

func cloneIDSet(in map[int64]struct{}) map[int64]struct{} {
	out := make(map[int64]struct{}, len(in))
	for id := range in {
		out[id] = struct{}{}
	}
	return out
}
