package admin

type AdminPolicyNode struct {
	id   int64
	name string
}

var (
	PMAdminPC            = AdminPolicyNode{id: -1, name: "PM_ADMIN"}
	PMAdminBaseOA        = AdminPolicyNode{id: -2, name: "PM_ADMIN:base"}
	PMAdminPolicyClasses = AdminPolicyNode{id: -3, name: "PM_ADMIN:policy_classes"}
	PMAdminObligations   = AdminPolicyNode{id: -4, name: "PM_ADMIN:obligations"}
	PMAdminProhibitions  = AdminPolicyNode{id: -5, name: "PM_ADMIN:prohibitions"}
	PMAdminOperations    = AdminPolicyNode{id: -6, name: "PM_ADMIN:operations"}
	PMAdminRoutines      = AdminPolicyNode{id: -7, name: "PM_ADMIN:routines"}
	allAdminPolicyNodes  = []AdminPolicyNode{PMAdminPC, PMAdminBaseOA, PMAdminPolicyClasses, PMAdminObligations, PMAdminProhibitions, PMAdminOperations, PMAdminRoutines}
)

func (n AdminPolicyNode) ConstantName() string {
	switch n {
	case PMAdminPC:
		return "PM_ADMIN_PC"
	case PMAdminBaseOA:
		return "PM_ADMIN_BASE_OA"
	case PMAdminPolicyClasses:
		return "PM_ADMIN_POLICY_CLASSES"
	case PMAdminObligations:
		return "PM_ADMIN_OBLIGATIONS"
	case PMAdminProhibitions:
		return "PM_ADMIN_PROHIBITIONS"
	case PMAdminOperations:
		return "PM_ADMIN_OPERATIONS"
	case PMAdminRoutines:
		return "PM_ADMIN_ROUTINES"
	default:
		return ""
	}
}

func (n AdminPolicyNode) NodeName() string {
	return n.name
}

func (n AdminPolicyNode) NodeID() int64 {
	return n.id
}

func IsAdminPolicyNode(id int64) bool {
	for _, node := range allAdminPolicyNodes {
		if node.id == id {
			return true
		}
	}
	return false
}
