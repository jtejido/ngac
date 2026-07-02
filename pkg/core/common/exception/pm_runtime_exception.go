package exception

type PMRuntimeException struct {
	msg string
	err error
}

func NewPMRuntimeException(msg string) *PMRuntimeException {
	return &PMRuntimeException{msg: msg}
}

func WrapPMRuntimeException(err error) *PMRuntimeException {
	return &PMRuntimeException{err: err}
}

func WrapPMRuntimeExceptionWithMessage(msg string, err error) *PMRuntimeException {
	return &PMRuntimeException{msg: msg, err: err}
}

func (e *PMRuntimeException) Error() string {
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

func (e *PMRuntimeException) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.err
}
