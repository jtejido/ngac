package scope

import (
	"github.com/jtejido/ngac/pkg/core/pap"
)

type Scope[V any, F any] interface {
	Copy() Scope[V, F]
	CopyFunctionsOnly() Scope[V, F]
	CopyFunctionsAndQueriesOnly() Scope[V, F]

	PAP() pap.Runtime
	SetPAP(pap.Runtime)

	Constants() map[string]V
	SetConstants(map[string]V)

	Variables() map[string]V
	SetVariables(map[string]V)

	Operations() map[string]F
	SetOperations(map[string]F)

	ParentScope() Scope[V, F]
	SetParentScope(Scope[V, F])

	GetOperation(name string) (F, error)
	OperationExists(name string) bool
	AddOperation(name string, f F) error

	GetVariable(name string) (V, error)
	VariableExists(name string) bool
	AddVariable(name string, v V) error
	UpdateVariable(name string, value V)
	OverwriteFromScope(scope Scope[V, F])
}

type BaseScope[V any, F any] struct {
	pap        pap.Runtime
	constants  map[string]V
	variables  map[string]V
	operations map[string]F
	parent     Scope[V, F]
}

func NewScope[V any, F any](p pap.Runtime, constants map[string]V, operations map[string]F) BaseScope[V, F] {
	return BaseScope[V, F]{
		pap:        p,
		constants:  constants,
		variables:  map[string]V{},
		operations: operations,
	}
}

func NewScopeWithParent[V any, F any](p pap.Runtime, constants map[string]V, operations map[string]F, parent Scope[V, F]) BaseScope[V, F] {
	scope := NewScope(p, constants, operations)
	scope.parent = parent
	return scope
}

func NewScopeFull[V any, F any](p pap.Runtime, constants, variables map[string]V, operations map[string]F, parent Scope[V, F]) BaseScope[V, F] {
	return BaseScope[V, F]{
		pap:        p,
		constants:  constants,
		variables:  variables,
		operations: operations,
		parent:     parent,
	}
}

func (s *BaseScope[V, F]) PAP() pap.Runtime                      { return s.pap }
func (s *BaseScope[V, F]) SetPAP(p pap.Runtime)                  { s.pap = p }
func (s *BaseScope[V, F]) Constants() map[string]V               { return s.constants }
func (s *BaseScope[V, F]) SetConstants(constants map[string]V)   { s.constants = constants }
func (s *BaseScope[V, F]) Variables() map[string]V               { return s.variables }
func (s *BaseScope[V, F]) SetVariables(variables map[string]V)   { s.variables = variables }
func (s *BaseScope[V, F]) Operations() map[string]F              { return s.operations }
func (s *BaseScope[V, F]) SetOperations(operations map[string]F) { s.operations = operations }
func (s *BaseScope[V, F]) ParentScope() Scope[V, F]              { return s.parent }
func (s *BaseScope[V, F]) SetParentScope(parent Scope[V, F])     { s.parent = parent }

func (s *BaseScope[V, F]) GetOperation(name string) (F, error) {
	operation, ok := s.operations[name]
	if !ok {
		var zero F
		return zero, NewUnknownOperationInScopeException(name)
	}
	return operation, nil
}

func (s *BaseScope[V, F]) OperationExists(name string) bool {
	_, ok := s.operations[name]
	return ok
}

func (s *BaseScope[V, F]) AddOperation(name string, f F) error {
	if s.parentHasOperation(name) || s.OperationExists(name) {
		return NewOperationAlreadyDefinedInScopeException(name)
	}
	s.operations[name] = f
	return nil
}

func (s *BaseScope[V, F]) GetVariable(name string) (V, error) {
	if variable, ok := s.constants[name]; ok {
		return variable, nil
	}
	if variable, ok := s.variables[name]; ok {
		return variable, nil
	}
	var zero V
	return zero, NewUnknownVariableInScopeException(name)
}

func (s *BaseScope[V, F]) VariableExists(name string) bool {
	_, ok := s.variables[name]
	return ok
}

func (s *BaseScope[V, F]) AddVariable(name string, v V) error {
	if s.parentHasVariable(name) || s.VariableExists(name) {
		return NewVariableAlreadyDefinedInScopeException(name)
	}
	s.variables[name] = v
	return nil
}

func (s *BaseScope[V, F]) UpdateVariable(name string, value V) {
	s.variables[name] = value
}

func (s *BaseScope[V, F]) OverwriteFromScope(scope Scope[V, F]) {
	for varName := range scope.Variables() {
		if _, ok := s.variables[varName]; !ok {
			continue
		}
		s.variables[varName] = scope.Variables()[varName]
	}
}

func (s *BaseScope[V, F]) parentHasVariable(name string) bool {
	return s.parent != nil && s.parent.VariableExists(name)
}

func (s *BaseScope[V, F]) parentHasOperation(name string) bool {
	return s.parent != nil && s.parent.OperationExists(name)
}
