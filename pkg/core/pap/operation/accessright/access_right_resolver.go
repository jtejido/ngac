package accessright

type UserDagResult interface {
	BorderTargets() map[int64]AccessRightSet
	Prohibitions() []ProhibitionLike
}

type TargetDagResult interface {
	PCMap() map[int64]AccessRightSet
	ReachedTargets() map[int64]struct{}
}

type ProhibitionLike interface {
	AccessRights() AccessRightSet
	Inclusions() map[int64]struct{}
	Exclusions() map[int64]struct{}
	Conjunctive() bool
}

func ResolvePrivileges(userCtx UserDagResult, targetCtx TargetDagResult, resourceAccessRights AccessRightSet) AccessRightSet {
	resolvedPCMap := resolvePCMap(targetCtx.PCMap(), resourceAccessRights)
	result := resolvePolicyClassAccessRightSets(resolvedPCMap)
	denied := ResolveDeniedAccessRights(userCtx.Prohibitions(), targetCtx)
	result.RemoveAll(denied)
	return result
}

func ResolveDeniedAccessRights(prohibitionsSet []ProhibitionLike, targetCtx TargetDagResult) AccessRightSet {
	denied := New()
	reachedTargets := targetCtx.ReachedTargets()
	for _, p := range prohibitionsSet {
		if isProhibitionSatisfied(p, reachedTargets) {
			denied.AddAll(p.AccessRights())
		}
	}
	return denied
}

func ComputeSatisfiedProhibitions(userDagResult UserDagResult, targetDagResult TargetDagResult) []ProhibitionLike {
	satisfied := make([]ProhibitionLike, 0)
	for _, p := range userDagResult.Prohibitions() {
		if isProhibitionSatisfied(p, targetDagResult.ReachedTargets()) {
			satisfied = append(satisfied, p)
		}
	}
	return satisfied
}

func resolvePCMap(targetCtx map[int64]AccessRightSet, resourceAccessRights AccessRightSet) map[int64]AccessRightSet {
	resolvedPCMap := make(map[int64]AccessRightSet, len(targetCtx))
	for pc, ops := range targetCtx {
		resolvedPCMap[pc] = resolveWildcardAccessRights(ops, resourceAccessRights)
	}
	return resolvedPCMap
}

func resolvePolicyClassAccessRightSets(pcMap map[int64]AccessRightSet) AccessRightSet {
	allowed := New()
	first := true
	for _, ops := range pcMap {
		if first {
			allowed.AddAll(ops)
			first = false
			continue
		}
		if ops.IsEmpty() {
			return New()
		}
		allowed.RetainAll(ops)
	}
	return allowed
}

func resolveWildcardAccessRights(accessRightSet AccessRightSet, resourceOps AccessRightSet) AccessRightSet {
	resolved := New()
	for ar := range accessRightSet {
		wildcard := WildcardAccessRightFromString(ar)
		if wildcard == nil {
			resolved.Add(ar)
		} else {
			resolved.AddAll(wildcard.ResolveAccessRights(resourceOps))
		}
	}
	return resolved
}

func isProhibitionSatisfied(p ProhibitionLike, reachedAttributes map[int64]struct{}) bool {
	inclusionSet := p.Inclusions()
	exclusionSet := p.Exclusions()
	isConjunctive := p.Conjunctive()

	if len(inclusionSet) == 0 && len(exclusionSet) == 0 {
		return false
	}

	if isConjunctive {
		for inc := range inclusionSet {
			if _, ok := reachedAttributes[inc]; !ok {
				return false
			}
		}
		for exc := range exclusionSet {
			if _, ok := reachedAttributes[exc]; ok {
				return false
			}
		}
		return true
	}

	for inc := range inclusionSet {
		if _, ok := reachedAttributes[inc]; ok {
			return true
		}
	}
	for exc := range exclusionSet {
		if _, ok := reachedAttributes[exc]; !ok {
			return true
		}
	}
	return false
}
