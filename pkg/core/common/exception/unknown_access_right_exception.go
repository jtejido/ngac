package exception

type UnknownAccessRightException struct{ *PMException }

func NewUnknownAccessRightException(ar string) *UnknownAccessRightException {
	return &UnknownAccessRightException{PMException: NewPMException("unknown access right " + `"` + ar + `"`)}
}
