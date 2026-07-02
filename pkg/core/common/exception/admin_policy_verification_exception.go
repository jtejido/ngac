package exception

type AdminPolicyVerificationException struct{ *PMException }

func NewAdminPolicyVerificationException(err error) *AdminPolicyVerificationException {
	return &AdminPolicyVerificationException{PMException: WrapPMExceptionWithMessage("error verifying admin policy node", err)}
}
