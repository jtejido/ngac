package exception

import "fmt"

type NodeIdExistsException struct{ *PMException }

func NewNodeIDExistsException(id int64) *NodeIdExistsException {
	return &NodeIdExistsException{PMException: NewPMException("node node " + fmt.Sprint(id) + " already exists")}
}
