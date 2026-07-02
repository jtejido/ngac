package exception

type ObligationNameExistsException struct{ *PMException }

func NewObligationNameExistsException(name string) *ObligationNameExistsException {
	return &ObligationNameExistsException{PMException: NewPMException("obligation with name " + name + " already exists")}
}
