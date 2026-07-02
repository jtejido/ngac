package exception

type InvalidAssignmentException struct{ *PMException }

func NewInvalidAssignmentException(msg string) *InvalidAssignmentException {
	return &InvalidAssignmentException{PMException: NewPMException(msg)}
}
