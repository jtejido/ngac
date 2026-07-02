package exception

type PMLFunctionNotDefinedException struct{ *PMException }

func NewPMLFunctionNotDefinedException(functionName string) *PMLFunctionNotDefinedException {
	return &PMLFunctionNotDefinedException{PMException: NewPMException("PML function " + functionName + " not defined")}
}
