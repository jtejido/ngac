package exception

type PMLFunctionAlreadyDefinedException struct{ *PMException }

func NewPMLFunctionAlreadyDefinedException(functionName string) *PMLFunctionAlreadyDefinedException {
	return &PMLFunctionAlreadyDefinedException{PMException: NewPMException("a function with the name " + `"` + functionName + `"` + " is already defined")}
}
