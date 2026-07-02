package exception

type NodeHasAscendantsException struct{ *PMException }

func NewNodeHasAscendantsException(node string) *NodeHasAscendantsException {
	return &NodeHasAscendantsException{PMException: NewPMException("cannot delete " + node + ", it has nodes assigned to it")}
}
