package accessright

type WildcardAccessRight string

const (
	Wildcard                 WildcardAccessRight = "*"
	AdminWildcard            WildcardAccessRight = "admin:*"
	ResourceWildcard         WildcardAccessRight = "resource:*"
	AdminGraphWildcard       WildcardAccessRight = "admin:graph:*"
	AdminGraphNodeWildcard   WildcardAccessRight = "admin:graph:node:*"
	AdminGraphAssignWildcard WildcardAccessRight = "admin:graph:assignment:*"
	AdminGraphAssocWildcard  WildcardAccessRight = "admin:graph:association:*"
	AdminProhibitionWildcard WildcardAccessRight = "admin:prohibition:*"
	AdminObligationWildcard  WildcardAccessRight = "admin:obligation:*"
	AdminOperationWildcard   WildcardAccessRight = "admin:operation:*"
	AdminPolicyWildcard      WildcardAccessRight = "admin:policy:*"
)

var wildcardAccessRights = map[WildcardAccessRight][]string{
	Wildcard: nil,
	AdminWildcard: func() []string {
		out := make([]string, 0, len(allAdminAccessRights))
		for _, ar := range allAdminAccessRights {
			out = append(out, ar.String())
		}
		return out
	}(),
	ResourceWildcard: nil,
	AdminGraphWildcard: {
		AdminGraphNodeCreate.String(),
		AdminGraphNodeDelete.String(),
		AdminGraphNodeUpdate.String(),
		AdminGraphAssignmentAscendantCreate.String(),
		AdminGraphAssignmentDescendantCreate.String(),
		AdminGraphAssignmentAscendantDelete.String(),
		AdminGraphAssignmentDescendantDelete.String(),
		AdminGraphAssociationUACreate.String(),
		AdminGraphAssociationTargetCreate.String(),
		AdminGraphAssociationUADelete.String(),
		AdminGraphAssociationTargetDelete.String(),
		AdminGraphPolicyClassList.String(),
		AdminGraphAssignmentList.String(),
		AdminGraphSubgraphList.String(),
		AdminGraphAssociationList.String(),
	},
	AdminGraphNodeWildcard: {
		AdminGraphNodeCreate.String(),
		AdminGraphNodeDelete.String(),
		AdminGraphNodeUpdate.String(),
		AdminGraphPolicyClassList.String(),
	},
	AdminGraphAssignWildcard: {
		AdminGraphAssignmentAscendantCreate.String(),
		AdminGraphAssignmentDescendantCreate.String(),
		AdminGraphAssignmentAscendantDelete.String(),
		AdminGraphAssignmentDescendantDelete.String(),
		AdminGraphAssignmentList.String(),
	},
	AdminGraphAssocWildcard: {
		AdminGraphAssociationUACreate.String(),
		AdminGraphAssociationTargetCreate.String(),
		AdminGraphAssociationUADelete.String(),
		AdminGraphAssociationTargetDelete.String(),
		AdminGraphAssociationList.String(),
	},
	AdminProhibitionWildcard: {
		AdminProhibitionNodeCreate.String(),
		AdminProhibitionProcessCreate.String(),
		AdminProhibitionInclusionCreate.String(),
		AdminProhibitionExclusionCreate.String(),
		AdminProhibitionNodeDelete.String(),
		AdminProhibitionProcessDelete.String(),
		AdminProhibitionInclusionDelete.String(),
		AdminProhibitionExclusionDelete.String(),
		AdminProhibitionList.String(),
	},
	AdminObligationWildcard: {
		AdminObligationCreate.String(),
		AdminObligationDelete.String(),
		AdminObligationList.String(),
	},
	AdminOperationWildcard: {
		AdminOperationCreate.String(),
		AdminOperationDelete.String(),
		AdminOperationList.String(),
	},
	AdminPolicyWildcard: {
		AdminPolicyReset.String(),
		AdminPolicySerialize.String(),
		AdminPolicyDeserialize.String(),
	},
}

var wildcardByPattern = func() map[string]WildcardAccessRight {
	m := make(map[string]WildcardAccessRight, len(wildcardAccessRights))
	for w := range wildcardAccessRights {
		m[w.String()] = w
	}
	return m
}()

func (w WildcardAccessRight) String() string {
	return string(w)
}

func (w WildcardAccessRight) ResolveAccessRights(resourceAccessRights AccessRightSet) AccessRightSet {
	switch w {
	case Wildcard:
		out := resourceAccessRights.Clone()
		out.AddAllStrings(wildcardAccessRights[AdminWildcard]...)
		return out
	case ResourceWildcard:
		return resourceAccessRights.Clone()
	default:
		return New(wildcardAccessRights[w]...)
	}
}

func WildcardAccessRightFromString(pattern string) *WildcardAccessRight {
	if w, ok := wildcardByPattern[pattern]; ok {
		return &w
	}
	return nil
}
