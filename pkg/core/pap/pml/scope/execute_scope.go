package scope

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	builtin "github.com/jtejido/ngac/pkg/core/pap/pml/operation/builtin"
)

type ExecuteScope struct {
	BaseScope[any, operation.Op]
}

func NewExecuteScope(p pap.Runtime) (*ExecuteScope, error) {
	return &ExecuteScope{
		BaseScope: NewScope[any, operation.Op](p, loadExecuteConstants(), loadExecuteOperations(p)),
	}, nil
}

func newExecuteScopeFull(p pap.Runtime, constants, variables map[string]any, operations map[string]operation.Op, parent Scope[any, operation.Op]) *ExecuteScope {
	return &ExecuteScope{
		BaseScope: NewScopeFull[any, operation.Op](p, constants, variables, operations, parent),
	}
}

func (s *ExecuteScope) Copy() Scope[any, operation.Op] {
	return newExecuteScopeFull(
		s.PAP(),
		cloneAnyMap(s.Constants()),
		cloneAnyMap(s.Variables()),
		cloneOpMap(s.Operations()),
		copyScopeAnyOp(s.ParentScope()),
	)
}

func (s *ExecuteScope) CopyFunctionsOnly() Scope[any, operation.Op] {
	filtered := map[string]operation.Op{}
	for name, op := range s.Operations() {
		if isFunctionOp(op) {
			filtered[name] = op
		}
	}
	return newExecuteScopeFull(
		s.PAP(),
		cloneAnyMap(s.Constants()),
		cloneAnyMap(s.Variables()),
		filtered,
		copyScopeAnyOp(s.ParentScope()),
	)
}

func (s *ExecuteScope) CopyFunctionsAndQueriesOnly() Scope[any, operation.Op] {
	filtered := map[string]operation.Op{}
	for name, op := range s.Operations() {
		if isFunctionOp(op) || isQueryOp(op) {
			filtered[name] = op
		}
	}
	return newExecuteScopeFull(
		s.PAP(),
		cloneAnyMap(s.Constants()),
		cloneAnyMap(s.Variables()),
		filtered,
		copyScopeAnyOp(s.ParentScope()),
	)
}

func loadExecuteConstants() map[string]any {
	return map[string]any{
		admin.PMAdminPC.ConstantName():            admin.PMAdminPC.NodeName(),
		admin.PMAdminBaseOA.ConstantName():        admin.PMAdminBaseOA.NodeName(),
		admin.PMAdminPolicyClasses.ConstantName(): admin.PMAdminPolicyClasses.NodeName(),
		admin.PMAdminObligations.ConstantName():   admin.PMAdminObligations.NodeName(),
		admin.PMAdminProhibitions.ConstantName():  admin.PMAdminProhibitions.NodeName(),
		admin.PMAdminOperations.ConstantName():    admin.PMAdminOperations.NodeName(),
		admin.PMAdminRoutines.ConstantName():      admin.PMAdminRoutines.NodeName(),
	}
}

func loadExecuteOperations(p pap.Runtime) map[string]operation.Op {
	out := builtin.BuiltinOperations()
	if p == nil || p.Query() == nil || p.Query().Operations() == nil {
		return out
	}
	ops, err := p.Query().Operations().GetOperations()
	if err != nil {
		return out
	}
	for _, opAny := range ops {
		if op, ok := opAny.(operation.Op); ok {
			out[op.GetName()] = op
		}
	}
	return out
}

func cloneAnyMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func cloneOpMap(in map[string]operation.Op) map[string]operation.Op {
	out := make(map[string]operation.Op, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func copyScopeAnyOp(parent Scope[any, operation.Op]) Scope[any, operation.Op] {
	if parent == nil {
		return nil
	}
	return parent.Copy()
}

func isFunctionOp(op operation.Op) bool {
	if provider, ok := any(op).(interface {
		GetSignature() pmloperation.PMLOperationSignature
	}); ok {
		return provider.GetSignature().Type() == pmloperation.OperationTypeFunction
	}
	marker, ok := any(op).(interface{ IsFunction() bool })
	return ok && marker.IsFunction()
}

func isQueryOp(op operation.Op) bool {
	if provider, ok := any(op).(interface {
		GetSignature() pmloperation.PMLOperationSignature
	}); ok {
		return provider.GetSignature().Type() == pmloperation.OperationTypeQuery
	}
	marker, ok := any(op).(interface{ IsQueryOperation() bool })
	return ok && marker.IsQueryOperation()
}
