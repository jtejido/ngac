package accessright

type AdminAccessRight string

const (
	AdminGraphNodeCreate                  AdminAccessRight = "admin:graph:node:create"
	AdminGraphNodeDelete                  AdminAccessRight = "admin:graph:node:delete"
	AdminGraphNodeUpdate                  AdminAccessRight = "admin:graph:node:update"
	AdminGraphAssignmentAscendantCreate   AdminAccessRight = "admin:graph:assignment:ascendant:create"
	AdminGraphAssignmentAscendantDelete   AdminAccessRight = "admin:graph:assignment:ascendant:delete"
	AdminGraphAssignmentDescendantCreate  AdminAccessRight = "admin:graph:assignment:descendant:create"
	AdminGraphAssignmentDescendantDelete  AdminAccessRight = "admin:graph:assignment:descendant:delete"
	AdminGraphAssociationUACreate         AdminAccessRight = "admin:graph:association:ua:create"
	AdminGraphAssociationTargetCreate     AdminAccessRight = "admin:graph:association:target:create"
	AdminGraphAssociationUADelete         AdminAccessRight = "admin:graph:association:ua:delete"
	AdminGraphAssociationTargetDelete     AdminAccessRight = "admin:graph:association:target:delete"
	AdminGraphPolicyClassList             AdminAccessRight = "admin:graph:node:pc:list"
	AdminGraphAssignmentList              AdminAccessRight = "admin:graph:assignment:list"
	AdminGraphSubgraphList                AdminAccessRight = "admin:graph:subgraph:list"
	AdminGraphAssociationList             AdminAccessRight = "admin:graph:association:list"
	AdminProhibitionNodeCreate            AdminAccessRight = "admin:prohibition:node:create"
	AdminProhibitionProcessCreate         AdminAccessRight = "admin:prohibition:process:create"
	AdminProhibitionInclusionCreate       AdminAccessRight = "admin:prohibition:inclusion:create"
	AdminProhibitionExclusionCreate       AdminAccessRight = "admin:prohibition:exclusion:create"
	AdminProhibitionNodeDelete            AdminAccessRight = "admin:prohibition:node:delete"
	AdminProhibitionProcessDelete         AdminAccessRight = "admin:prohibition:process:delete"
	AdminProhibitionInclusionDelete       AdminAccessRight = "admin:prohibition:inclusion:delete"
	AdminProhibitionExclusionDelete       AdminAccessRight = "admin:prohibition:exclusion:delete"
	AdminProhibitionList                  AdminAccessRight = "admin:prohibition:list"
	AdminObligationCreate                 AdminAccessRight = "admin:obligation:create"
	AdminObligationDelete                 AdminAccessRight = "admin:obligation:delete"
	AdminObligationList                   AdminAccessRight = "admin:obligation:list"
	AdminOperationCreate                  AdminAccessRight = "admin:operation:create"
	AdminOperationDelete                  AdminAccessRight = "admin:operation:delete"
	AdminOperationList                    AdminAccessRight = "admin:operation:list"
	AdminPolicyReset                      AdminAccessRight = "admin:policy:reset"
	AdminPolicySerialize                  AdminAccessRight = "admin:policy:serialize"
	AdminPolicyDeserialize                AdminAccessRight = "admin:policy:deserialize"
	AdminPolicyResourceAccessRightsUpdate AdminAccessRight = "admin:policy:resource_access_rights:update"
	AdminAccessQuery                      AdminAccessRight = "admin:access:query"
)

var allAdminAccessRights = []AdminAccessRight{
	AdminGraphNodeCreate,
	AdminGraphNodeDelete,
	AdminGraphNodeUpdate,
	AdminGraphAssignmentAscendantCreate,
	AdminGraphAssignmentAscendantDelete,
	AdminGraphAssignmentDescendantCreate,
	AdminGraphAssignmentDescendantDelete,
	AdminGraphAssociationUACreate,
	AdminGraphAssociationTargetCreate,
	AdminGraphAssociationUADelete,
	AdminGraphAssociationTargetDelete,
	AdminGraphPolicyClassList,
	AdminGraphAssignmentList,
	AdminGraphSubgraphList,
	AdminGraphAssociationList,
	AdminProhibitionNodeCreate,
	AdminProhibitionProcessCreate,
	AdminProhibitionInclusionCreate,
	AdminProhibitionExclusionCreate,
	AdminProhibitionNodeDelete,
	AdminProhibitionProcessDelete,
	AdminProhibitionInclusionDelete,
	AdminProhibitionExclusionDelete,
	AdminProhibitionList,
	AdminObligationCreate,
	AdminObligationDelete,
	AdminObligationList,
	AdminOperationCreate,
	AdminOperationDelete,
	AdminOperationList,
	AdminPolicyReset,
	AdminPolicySerialize,
	AdminPolicyDeserialize,
	AdminPolicyResourceAccessRightsUpdate,
	AdminAccessQuery,
}

var adminAccessRightByValue = func() map[string]AdminAccessRight {
	m := make(map[string]AdminAccessRight, len(allAdminAccessRights))
	for _, ar := range allAdminAccessRights {
		m[string(ar)] = ar
	}
	return m
}()

func (a AdminAccessRight) String() string {
	return string(a)
}

func FromString(value string) *AdminAccessRight {
	if ar, ok := adminAccessRightByValue[value]; ok {
		return &ar
	}
	return nil
}

func All() []AdminAccessRight {
	out := make([]AdminAccessRight, len(allAdminAccessRights))
	copy(out, allAdminAccessRights)
	return out
}
