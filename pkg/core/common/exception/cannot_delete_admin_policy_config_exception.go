package exception

type CannotDeleteAdminPolicyConfigException struct{ *PMException }

func NewCannotDeleteAdminPolicyConfigException() *CannotDeleteAdminPolicyConfigException {
	return &CannotDeleteAdminPolicyConfigException{PMException: NewPMException("cannot delete nodes or assignments in AdminPolicy")}
}
