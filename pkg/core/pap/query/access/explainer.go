package access

import (
	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	commonprohibition "github.com/jtejido/ngac/pkg/core/common/prohibition"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	explainmodel "github.com/jtejido/ngac/pkg/core/pap/query/model/explain"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type Explainer struct {
	policyStore store.PolicyStore
}

func NewExplainer(policyStore store.PolicyStore) Explainer {
	return Explainer{policyStore: policyStore}
}

func (e Explainer) Explain(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext) (explainmodel.Explain, error) {
	resolvedPaths, err := e.resolvePaths(userCtx, targetCtx)
	if err != nil {
		return explainmodel.Explain{}, err
	}

	userDagResult, err := NewUserEvaluator(e.policyStore).Evaluate(userCtx)
	if err != nil {
		return explainmodel.Explain{}, err
	}
	targetDagResult, err := NewTargetEvaluator(e.policyStore).Evaluate(userDagResult, targetCtx)
	if err != nil {
		return explainmodel.Explain{}, err
	}
	resourceAccessRights, err := e.policyStore.Operations().GetResourceAccessRights()
	if err != nil {
		return explainmodel.Explain{}, err
	}

	priv := accessright.ResolvePrivileges(userDagResult, targetDagResult, resourceAccessRights)
	deniedPriv := accessright.ResolveDeniedAccessRights(userDagResult.Prohibitions(), targetDagResult)
	satisfied := accessright.ComputeSatisfiedProhibitions(userDagResult, targetDagResult)
	prohibitions := make([]commonprohibition.Prohibition, 0, len(satisfied))
	for _, p := range satisfied {
		if v, ok := p.(*commonprohibition.Prohibition); ok {
			prohibitions = append(prohibitions, *v)
		}
	}

	return explainmodel.NewExplain(priv, resolvedPaths, deniedPriv, prohibitions), nil
}

func (e Explainer) resolvePaths(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext) ([]explainmodel.PolicyClassExplain, error) {
	userExplainer := NewUserExplainer(e.policyStore)
	targetExplainer := NewTargetExplainer(e.policyStore)

	targetPaths, err := targetExplainer.ExplainTarget(targetCtx)
	if err != nil {
		return nil, err
	}
	userPaths, err := userExplainer.ExplainIntersectionOfTargetPaths(userCtx, targetPaths)
	if err != nil {
		return nil, err
	}

	result := make([]explainmodel.PolicyClassExplain, 0, len(targetPaths))
	for pcID, targetPathAssociations := range targetPaths {
		pcNode, err := e.policyStore.Graph().GetNodeByID(pcID)
		if err != nil {
			return nil, err
		}
		paths, err := e.getExplainNodePaths(targetPathAssociations, userPaths)
		if err != nil {
			return nil, err
		}
		arset := e.getARSetFromPaths(paths)
		result = append(result, explainmodel.NewPolicyClassExplain(*commonnode.NewNodeFromNode(pcNode), arset, paths))
	}

	return result, nil
}

func (e Explainer) getExplainNodePaths(targetPathAssociations []targetPathAssoc, userPaths map[int64][][]int64) ([][]explainmodel.ExplainNode, error) {
	paths := make([][]explainmodel.ExplainNode, 0, len(targetPathAssociations))
	for _, targetPathEntry := range targetPathAssociations {
		explainNodes := make([]explainmodel.ExplainNode, 0, len(targetPathEntry.pathIDs))
		for _, nodeID := range targetPathEntry.pathIDs {
			n, err := e.policyStore.Graph().GetNodeByID(nodeID)
			if err != nil {
				return nil, err
			}
			explainAssocs := []explainmodel.ExplainAssociation{}
			for _, pathAssoc := range targetPathEntry.associations {
				if pathAssoc.Target() != nodeID {
					continue
				}
				uaNode, err := e.policyStore.Graph().GetNodeByID(pathAssoc.Source())
				if err != nil {
					return nil, err
				}
				userPathsToAssoc, err := e.toExplainPaths(userPaths[pathAssoc.Source()])
				if err != nil {
					return nil, err
				}
				explainAssocs = append(explainAssocs, explainmodel.NewExplainAssociation(*commonnode.NewNodeFromNode(uaNode), pathAssoc.AccessRightSet(), userPathsToAssoc))
			}
			explainNodes = append(explainNodes, explainmodel.NewExplainNode(*commonnode.NewNodeFromNode(n), explainAssocs))
		}
		paths = append(paths, explainNodes)
	}
	return paths, nil
}

func (e Explainer) toExplainPaths(paths [][]int64) ([]explainmodel.Path, error) {
	out := make([]explainmodel.Path, 0, len(paths))
	for _, p := range paths {
		nodes := make([]commonnode.Node, 0, len(p))
		for _, id := range p {
			n, err := e.policyStore.Graph().GetNodeByID(id)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, *commonnode.NewNodeFromNode(n))
		}
		out = append(out, explainmodel.NewPathFromSlice(nodes))
	}
	return out, nil
}

func (e Explainer) getARSetFromPaths(paths [][]explainmodel.ExplainNode) accessright.AccessRightSet {
	accessRightSet := accessright.New()
	for _, path := range paths {
		for _, explainNode := range path {
			for _, association := range explainNode.Associations() {
				if len(association.UserPaths()) == 0 {
					continue
				}
				accessRightSet.AddAll(association.ARSet())
			}
		}
	}
	return accessRightSet
}

func cloneAssociations(in []papgraph.Association) []papgraph.Association {
	out := make([]papgraph.Association, len(in))
	copy(out, in)
	return out
}
