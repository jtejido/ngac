package exception

type UnknownPatternException struct{ *PMException }

func NewUnknownPatternException() *UnknownPatternException {
	return &UnknownPatternException{PMException: NewPMException("unknown pattern")}
}
