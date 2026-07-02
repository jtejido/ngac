package scope

import "fmt"

type UnknownVariableInScopeException struct {
	*PMLScopeException
}

func NewUnknownVariableInScopeException(name string) *UnknownVariableInScopeException {
	return &UnknownVariableInScopeException{
		PMLScopeException: NewPMLScopeException(fmt.Sprintf("unknown variable '%s' in scope", name)),
	}
}
