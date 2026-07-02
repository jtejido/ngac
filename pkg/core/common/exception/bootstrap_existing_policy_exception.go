package exception

type BootstrapExistingPolicyException struct{ *PMException }

func NewBootstrapExistingPolicyException() *BootstrapExistingPolicyException {
	return &BootstrapExistingPolicyException{PMException: NewPMException("cannot bootstrap when a policy already exists")}
}
