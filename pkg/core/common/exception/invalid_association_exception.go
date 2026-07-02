package exception

type InvalidAssociationException struct{ *PMException }

func NewInvalidAssociationException(msg string) *InvalidAssociationException {
	return &InvalidAssociationException{PMException: NewPMException(msg)}
}
