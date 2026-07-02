package exception

type PMLConstantAlreadyDefinedException struct{ *PMException }

func NewPMLConstantAlreadyDefinedException(name string) *PMLConstantAlreadyDefinedException {
	return &PMLConstantAlreadyDefinedException{PMException: NewPMException("constant " + `"` + name + `"` + " is already defined")}
}
