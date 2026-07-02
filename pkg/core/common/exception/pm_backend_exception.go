package exception

type PMBackendException struct{ *PMException }

func NewPMBackendException(err error) *PMBackendException {
	return &PMBackendException{PMException: WrapPMException(err)}
}

func NewPMBackendExceptionWithMessage(msg string, err error) *PMBackendException {
	return &PMBackendException{PMException: WrapPMExceptionWithMessage(msg, err)}
}

func NewPMBackendExceptionMessage(msg string) *PMBackendException {
	return &PMBackendException{PMException: NewPMException(msg)}
}
