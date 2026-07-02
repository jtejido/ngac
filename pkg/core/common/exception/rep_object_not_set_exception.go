package exception

type RepObjectNotSetException struct{ *PMException }

func NewRepObjectNotSetException(node string) *RepObjectNotSetException {
	return &RepObjectNotSetException{PMException: NewPMException("the rep object has not been set for " + node)}
}
