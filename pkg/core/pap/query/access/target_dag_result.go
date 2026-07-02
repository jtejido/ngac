package access

import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

type TargetDagResult struct {
	pcMap          map[int64]accessright.AccessRightSet
	reachedTargets map[int64]struct{}
}

func NewTargetDagResult(pcMap map[int64]accessright.AccessRightSet, reachedTargets map[int64]struct{}) TargetDagResult {
	return TargetDagResult{
		pcMap:          pcMap,
		reachedTargets: reachedTargets,
	}
}

func (t TargetDagResult) PCMap() map[int64]accessright.AccessRightSet {
	return t.pcMap
}

func (t TargetDagResult) ReachedTargets() map[int64]struct{} {
	return t.reachedTargets
}
