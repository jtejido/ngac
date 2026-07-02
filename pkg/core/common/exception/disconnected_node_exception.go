package exception

import "fmt"

type DisconnectedNodeException struct{ *PMException }

func NewDisconnectedNodeException(ascendant, descendant string) *DisconnectedNodeException {
	return &DisconnectedNodeException{PMException: NewPMException("deassigning " + ascendant + " from " + descendant + " would make " + ascendant + " a disconnected node")}
}

func NewDisconnectedNodeTypeException(node string, nodeType fmt.Stringer) *DisconnectedNodeException {
	return &DisconnectedNodeException{PMException: NewPMException(node + " is of type " + nodeType.String() + " which is required to be assigned to at least one node initially")}
}
