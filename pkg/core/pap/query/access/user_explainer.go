package access

import (
	papdag "github.com/jtejido/ngac/pkg/core/pap/graph/dag"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type UserExplainer struct {
	policyStore store.PolicyStore
}

func NewUserExplainer(policyStore store.PolicyStore) UserExplainer {
	return UserExplainer{policyStore: policyStore}
}

func (e UserExplainer) ExplainIntersectionOfTargetPaths(userCtx policyctx.UserContext, targetPaths map[int64][]targetPathAssoc) (map[int64][][]int64, error) {
	associationUAPaths := map[int64][][]int64{}
	uasFromTargetPathAssociations := e.getUAsFromTargetPathAssociations(targetPaths)
	pathsToUAs := map[int64][][]int64{}
	for ua := range uasFromTargetPathAssociations {
		pathsToUAs[ua] = [][]int64{{ua}}
	}

	walker := papdag.NewDepthFirstGraphWalker(e.policyStore.Graph().GetAdjacentDescendants)
	walker.WithPropagator(func(src, dst int64) error {
		if _, ok := uasFromTargetPathAssociations[src]; !ok {
			if _, ok := pathsToUAs[src]; !ok {
				return nil
			}
		}

		srcPaths := pathsToUAs[src]
		dstPaths := pathsToUAs[dst]
		for _, srcPath := range srcPaths {
			copyPath := append([]int64{dst}, srcPath...)
			dstPaths = append(dstPaths, copyPath)
		}
		pathsToUAs[dst] = dstPaths
		return nil
	})

	nodeIDs, err := userCtx.ResolveNodeIDs(e.policyStore.Graph())
	if err != nil {
		return nil, err
	}
	for _, nodeID := range nodeIDs {
		if err := walker.Walk(nodeID); err != nil {
			return nil, err
		}
	}

	for _, nodeID := range nodeIDs {
		userPaths := pathsToUAs[nodeID]
		for _, userPath := range userPaths {
			assocUA := userPath[len(userPath)-1]
			associationUAPaths[assocUA] = append(associationUAPaths[assocUA], userPath)
		}
	}

	return associationUAPaths, nil
}

func (e UserExplainer) getUAsFromTargetPathAssociations(targetPaths map[int64][]targetPathAssoc) map[int64]struct{} {
	uas := map[int64]struct{}{}
	for _, pathAssociations := range targetPaths {
		for _, pathAssociation := range pathAssociations {
			for _, association := range pathAssociation.associations {
				uas[association.Source()] = struct{}{}
			}
		}
	}
	return uas
}
