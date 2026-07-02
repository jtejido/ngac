package exception

type UnknownTypeException struct{ *PMException }

func NewUnknownTypeException(nodeType string) *UnknownTypeException {
	return &UnknownTypeException{PMException: NewPMException("unknown node type " + nodeType)}
}
