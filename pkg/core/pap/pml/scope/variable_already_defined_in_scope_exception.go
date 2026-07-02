package scope

import "fmt"

type VariableAlreadyDefinedInScopeException struct {
	*PMLScopeException
}

func NewVariableAlreadyDefinedInScopeException(varName string) *VariableAlreadyDefinedInScopeException {
	return &VariableAlreadyDefinedInScopeException{
		PMLScopeException: NewPMLScopeException(fmt.Sprintf("variable '%s' already defined in scope", varName)),
	}
}
