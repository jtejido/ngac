package exception

type AdminOperationDoesNotExistException struct{ *PMException }

func NewAdminOperationDoesNotExistException(opName string) *AdminOperationDoesNotExistException {
	return &AdminOperationDoesNotExistException{PMException: NewPMException("PM admin operation " + opName + " does not exist")}
}
