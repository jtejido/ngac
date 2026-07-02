package exception

import "fmt"

type NodeReferencedInObligationException struct{ *PMException }

func NewNodeReferencedInObligationException(nodeToDelete string, obligations []string) *NodeReferencedInObligationException {
	return &NodeReferencedInObligationException{PMException: NewPMException(fmt.Sprintf("cannot delete %q because it is referenced in obligations %v", nodeToDelete, obligations))}
}
