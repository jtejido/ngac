package event

type EventPattern struct {
	SubjectPattern   any
	OperationPattern any
}

func NewEventPattern(subjectPattern, operationPattern any) EventPattern {
	return EventPattern{SubjectPattern: subjectPattern, OperationPattern: operationPattern}
}
