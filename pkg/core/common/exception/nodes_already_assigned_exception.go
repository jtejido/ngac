package exception

import "fmt"

type NodesAlreadyAssignedException struct{ *PMException }

func NewNodesAlreadyAssignedException(ua, target string) *NodesAlreadyAssignedException {
	return &NodesAlreadyAssignedException{PMException: NewPMException(fmt.Sprintf("cannot associate %q with %q, %q is already assigned to %q", ua, target, ua, target))}
}
