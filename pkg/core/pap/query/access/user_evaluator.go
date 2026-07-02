package access

import (
	papdag "github.com/jtejido/ngac/pkg/core/pap/graph/dag"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type UserEvaluator struct {
	policyStore store.PolicyStore
}

func NewUserEvaluator(policyStore store.PolicyStore) UserEvaluator {
	return UserEvaluator{policyStore: policyStore}
}

func (e UserEvaluator) Evaluate(ctx policyctx.UserContext) (UserDagResult, error) {
	borderTargets := map[int64]accessright.AccessRightSet{}
	reachedProhibitions := []accessright.ProhibitionLike{}

	process := ctx.GetProcess()
	if process != "" {
		prohibitions, err := e.policyStore.Prohibitions().GetProcessProhibitions(process)
		if err != nil {
			return UserDagResult{}, err
		}
		for _, p := range prohibitions {
			cp := p
			reachedProhibitions = append(reachedProhibitions, &cp)
		}
	}

	walker := papdag.NewBreadthFirstGraphWalker(e.policyStore.Graph().GetAdjacentDescendants)
	walker.WithVisitor(func(nodeID int64) error {
		nodePros, err := e.policyStore.Prohibitions().GetNodeProhibitions(nodeID)
		if err != nil {
			return err
		}
		for _, p := range nodePros {
			cp := p
			reachedProhibitions = append(reachedProhibitions, &cp)
		}
		associations, err := e.policyStore.Graph().GetAssociationsWithSource(nodeID)
		if err != nil {
			return err
		}
		for _, association := range associations {
			if _, ok := borderTargets[association.Target()]; !ok {
				borderTargets[association.Target()] = accessright.New()
			}
			borderTargets[association.Target()].AddAll(association.AccessRightSet())
		}
		return nil
	})

	ids, err := ctx.ResolveNodeIDs(e.policyStore.Graph())
	if err != nil {
		return UserDagResult{}, err
	}
	for _, id := range ids {
		if err := walker.Walk(id); err != nil {
			return UserDagResult{}, err
		}
	}
	return NewUserDagResult(borderTargets, reachedProhibitions), nil
}
