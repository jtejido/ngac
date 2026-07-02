package exception

type OperationExistsException struct{ *PMException }

func NewOperationExistsException(op string) *OperationExistsException {
	return &OperationExistsException{PMException: NewPMException("a function with the name '" + op + "' already exists")}
}
