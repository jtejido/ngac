package scope

import "fmt"

type OperationAlreadyDefinedInScopeException struct {
	*PMLScopeException
}

func NewOperationAlreadyDefinedInScopeException(name string) *OperationAlreadyDefinedInScopeException {
	return &OperationAlreadyDefinedInScopeException{
		PMLScopeException: NewPMLScopeException(fmt.Sprintf("operation '%s' already defined in scope", name)),
	}
}
