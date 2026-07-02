package exception

type OperationDoesNotExistException struct{ *PMException }

func NewOperationDoesNotExistException(op string) *OperationDoesNotExistException {
	return &OperationDoesNotExistException{PMException: NewPMException("operation " + op + " does not exist")}
}
