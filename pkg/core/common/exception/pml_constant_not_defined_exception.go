package exception

type PMLConstantNotDefinedException struct{ *PMException }

func NewPMLConstantNotDefinedException(c string) *PMLConstantNotDefinedException {
	return &PMLConstantNotDefinedException{PMException: NewPMException("PML constant " + c + " not defined")}
}
