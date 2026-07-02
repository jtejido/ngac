package exception

type ObligationDoesNotExistException struct{ *PMException }

func NewObligationDoesNotExistException(name string) *ObligationDoesNotExistException {
	return &ObligationDoesNotExistException{PMException: NewPMException("obligation with name " + name + " does not exist")}
}
