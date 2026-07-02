package exception

type AssignmentCausesLoopException struct{ *PMException }

func NewAssignmentCausesLoopException(ascendant, descendant string) *AssignmentCausesLoopException {
	return &AssignmentCausesLoopException{PMException: NewPMException("a relation between " + ascendant + " and " + descendant + " would cause a loop in the graph")}
}
