package access

import (
	"strconv"
	"strings"

	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	papdag "github.com/jtejido/ngac/pkg/core/pap/graph/dag"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type targetPathAssoc struct {
	pathIDs      []int64
	associations []papgraph.Association
}

type TargetExplainer struct {
	policyStore store.PolicyStore
}

func NewTargetExplainer(policyStore store.PolicyStore) TargetExplainer {
	return TargetExplainer{policyStore: policyStore}
}

func (e TargetExplainer) ExplainTarget(targetCtx policyctx.TargetContext) (map[int64][]targetPathAssoc, error) {
	policyClasses, err := e.policyStore.Graph().GetPolicyClasses()
	if err != nil {
		return nil, err
	}

	pcPathAssociations := map[int64][]targetPathAssoc{}
	for _, pc := range policyClasses {
		pcPathAssociations[pc] = []targetPathAssoc{{pathIDs: []int64{pc}, associations: []papgraph.Association{}}}
	}

	walker := papdag.NewDepthFirstGraphWalker(e.policyStore.Graph().GetAdjacentDescendants)
	walker.WithPropagator(func(src, dst int64) error {
		srcPathAssocs := pcPathAssociations[src]
		dstPathAssocs := pcPathAssociations[dst]

		incoming, err := e.policyStore.Graph().GetAssociationsWithTarget(dst)
		if err != nil {
			return err
		}

		for _, entry := range srcPathAssocs {
			targetPath := append([]int64{dst}, entry.pathIDs...)
			associations := append([]papgraph.Association{}, entry.associations...)
			associations = append(associations, incoming...)
			dstPathAssocs = mergeTargetPathAssoc(dstPathAssocs, targetPathAssoc{pathIDs: targetPath, associations: associations})
		}

		pcPathAssociations[dst] = dstPathAssocs
		return nil
	})

	targetIDs, err := targetCtx.ResolveNodeIDs(e.policyStore.Graph())
	if err != nil {
		return nil, err
	}
	nodes := make([]int64, 0, len(targetIDs))
	if _, ok := targetCtx.(policyctx.NodeTargetContext); ok {
		nodeID := targetIDs[0]
		targetNode, err := e.policyStore.Graph().GetNodeByID(nodeID)
		if err != nil {
			return nil, err
		}
		walkID := nodeID
		if targetNode.GetType() == commonnode.PC {
			walkID = -3
		}
		nodes = append(nodes, nodeID)
		if err := walker.Walk(walkID); err != nil {
			return nil, err
		}
	} else {
		nodes = append(nodes, targetIDs...)
		for _, id := range targetIDs {
			if err := walker.Walk(id); err != nil {
				return nil, err
			}
		}
	}

	pcMap := map[int64][]targetPathAssoc{}
	for _, target := range nodes {
		targetPathAssocs := pcPathAssociations[target]
		for _, entry := range targetPathAssocs {
			pc := entry.pathIDs[len(entry.pathIDs)-1]
			pcMap[pc] = mergeTargetPathAssoc(pcMap[pc], entry)
		}
	}

	return pcMap, nil
}

func mergeTargetPathAssoc(existing []targetPathAssoc, candidate targetPathAssoc) []targetPathAssoc {
	key := targetPathAssocKey(candidate.pathIDs)
	for i, entry := range existing {
		if targetPathAssocKey(entry.pathIDs) == key {
			existing[i] = targetPathAssoc{
				pathIDs:      append([]int64{}, candidate.pathIDs...),
				associations: append([]papgraph.Association{}, candidate.associations...),
			}
			return existing
		}
	}
	return append(existing, targetPathAssoc{
		pathIDs:      append([]int64{}, candidate.pathIDs...),
		associations: append([]papgraph.Association{}, candidate.associations...),
	})
}

func targetPathAssocKey(pathIDs []int64) string {
	parts := make([]string, len(pathIDs))
	for i, id := range pathIDs {
		parts[i] = strconv.FormatInt(id, 10)
	}
	return strings.Join(parts, "->")
}
