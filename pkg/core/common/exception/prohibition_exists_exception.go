package exception

type ProhibitionExistsException struct{ *PMException }

func NewProhibitionExistsException(name string) *ProhibitionExistsException {
	return &ProhibitionExistsException{PMException: NewPMException("a prohibition with the name " + name + " already exists")}
}
