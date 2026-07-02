package exception

type ProhibitionDoesNotExistException struct{ *PMException }

func NewProhibitionDoesNotExistException(name string) *ProhibitionDoesNotExistException {
	return &ProhibitionDoesNotExistException{PMException: NewPMException("prohibition with the name " + name + " does not exist")}
}
