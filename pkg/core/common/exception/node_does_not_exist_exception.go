package exception

import "fmt"

type NodeDoesNotExistException struct{ *PMException }

func NewNodeDoesNotExistExceptionByID(id int64) *NodeDoesNotExistException {
	return &NodeDoesNotExistException{PMException: NewPMException(fmt.Sprintf("a node with the id %q does not exist", fmt.Sprint(id)))}
}

func NewNodeDoesNotExistException(name string) *NodeDoesNotExistException {
	return &NodeDoesNotExistException{PMException: NewPMException("a node with the name " + `"` + name + `"` + " does not exist")}
}
