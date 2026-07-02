package exception

import "fmt"

type NodeReferencedInProhibitionException struct{ *PMException }

func NewNodeReferencedInProhibitionException(nodeToDelete, prohibitionName string) *NodeReferencedInProhibitionException {
	return &NodeReferencedInProhibitionException{PMException: NewPMException(fmt.Sprintf("cannot delete %q because it is referenced in prohibition %q", nodeToDelete, prohibitionName))}
}
