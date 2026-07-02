package scope

import "fmt"

type UnknownOperationInScopeException struct {
	*PMLScopeException
}

func NewUnknownOperationInScopeException(operationName string) *UnknownOperationInScopeException {
	return &UnknownOperationInScopeException{
		PMLScopeException: NewPMLScopeException(fmt.Sprintf("unknown operation '%s' in scope", operationName)),
	}
}
