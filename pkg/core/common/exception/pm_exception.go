package exception

type PMException struct {
	msg string
	err error
}

func NewPMException(msg string) *PMException {
	return &PMException{msg: msg}
}

func WrapPMException(err error) *PMException {
	return &PMException{err: err}
}

func WrapPMExceptionWithMessage(msg string, err error) *PMException {
	return &PMException{msg: msg, err: err}
}

func (e *PMException) Error() string {
	if e == nil {
		return ""
	}
	if e.msg != "" {
		return e.msg
	}
	if e.err != nil {
		return e.err.Error()
	}
	return ""
}

func (e *PMException) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.err
}
