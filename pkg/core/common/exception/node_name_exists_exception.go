package exception

type NodeNameExistsException struct{ *PMException }

func NewNodeNameExistsException(nodeName string) *NodeNameExistsException {
	return &NodeNameExistsException{PMException: NewPMException("a node with the name " + nodeName + " already exists")}
}
