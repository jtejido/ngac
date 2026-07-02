package scope

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	builtin "github.com/jtejido/ngac/pkg/core/pap/pml/operation/builtin"
)

type CompileScope struct {
	BaseScope[compiler.Variable, pmloperation.PMLOperationSignature]
}

func NewCompileScope(p pap.Runtime) (*CompileScope, error) {
	operations, err := loadCompileOperations(p)
	if err != nil {
		return nil, err
	}
	return &CompileScope{
		BaseScope: NewScope(p, loadCompileConstants(), operations),
	}, nil
}

func newCompileScopeFull(
	p pap.Runtime,
	constants map[string]compiler.Variable,
	variables map[string]compiler.Variable,
	operations map[string]pmloperation.PMLOperationSignature,
	parent Scope[compiler.Variable, pmloperation.PMLOperationSignature],
) *CompileScope {
	return &CompileScope{
		BaseScope: NewScopeFull(p, constants, variables, operations, parent),
	}
}

func (s *CompileScope) Copy() Scope[compiler.Variable, pmloperation.PMLOperationSignature] {
	var parent Scope[compiler.Variable, pmloperation.PMLOperationSignature]
	if s.ParentScope() != nil {
		parent = s.ParentScope().Copy()
	}
	return newCompileScopeFull(s.PAP(), copyVariableMap(s.Constants()), copyVariableMap(s.Variables()), copySignatureMap(s.Operations()), parent)
}

func (s *CompileScope) CopyFunctionsOnly() Scope[compiler.Variable, pmloperation.PMLOperationSignature] {
	filtered := map[string]pmloperation.PMLOperationSignature{}
	for name, op := range s.Operations() {
		if op.Type() == pmloperation.OperationTypeFunction {
			filtered[name] = op
		}
	}
	var parent Scope[compiler.Variable, pmloperation.PMLOperationSignature]
	if s.ParentScope() != nil {
		parent = s.ParentScope().Copy()
	}
	return newCompileScopeFull(s.PAP(), copyVariableMap(s.Constants()), copyVariableMap(s.Variables()), filtered, parent)
}

func (s *CompileScope) CopyFunctionsAndQueriesOnly() Scope[compiler.Variable, pmloperation.PMLOperationSignature] {
	filtered := map[string]pmloperation.PMLOperationSignature{}
	for name, op := range s.Operations() {
		if op.Type() == pmloperation.OperationTypeFunction || op.Type() == pmloperation.OperationTypeQuery {
			filtered[name] = op
		}
	}
	var parent Scope[compiler.Variable, pmloperation.PMLOperationSignature]
	if s.ParentScope() != nil {
		parent = s.ParentScope().Copy()
	}
	return newCompileScopeFull(s.PAP(), copyVariableMap(s.Constants()), copyVariableMap(s.Variables()), filtered, parent)
}

func loadCompileConstants() map[string]compiler.Variable {
	constants := map[string]compiler.Variable{}
	for _, node := range []admin.AdminPolicyNode{
		admin.PMAdminPC,
		admin.PMAdminBaseOA,
		admin.PMAdminPolicyClasses,
		admin.PMAdminObligations,
		admin.PMAdminProhibitions,
		admin.PMAdminOperations,
		admin.PMAdminRoutines,
	} {
		constants[node.ConstantName()] = compiler.NewVariable(node.ConstantName(), typepkg.STRING_TYPE, true)
	}
	return constants
}

func loadCompileOperations(p pap.Runtime) (map[string]pmloperation.PMLOperationSignature, error) {
	signatures := map[string]pmloperation.PMLOperationSignature{}

	for _, op := range builtin.BuiltinOperations() {
		signatures[op.GetName()] = createOperationSignature(op)
	}

	ops, err := p.Query().Operations().GetOperations()
	if err != nil {
		return nil, err
	}
	for _, opAny := range ops {
		op, ok := opAny.(operation.Op)
		if !ok {
			continue
		}
		signatures[op.GetName()] = createOperationSignature(op)
	}

	for _, adminOp := range operation.ADMIN_OPERATIONS {
		signatures[adminOp.GetName()] = createOperationSignature(adminOp)
	}

	return signatures, nil
}

func createOperationSignature(op operation.Op) pmloperation.PMLOperationSignature {
	if provider, ok := any(op).(interface {
		GetSignature() pmloperation.PMLOperationSignature
	}); ok {
		return provider.GetSignature()
	}
	return pmloperation.NewPMLOperationSignatureWithEvents(
		classifyOperation(op),
		op.GetName(),
		op.GetReturnType(),
		op.GetFormalParameters(),
		op.GetEventParameters(),
		append([]reqcap.RequiredCapability{}, op.GetRequiredCapabilities()...),
	)
}

func classifyOperation(op operation.Op) pmloperation.OperationType {
	if provider, ok := any(op).(interface {
		GetSignature() pmloperation.PMLOperationSignature
	}); ok {
		return provider.GetSignature().Type()
	}
	switch {
	case hasFunctionKind(op):
		return pmloperation.OperationTypeFunction
	case hasQueryKind(op):
		return pmloperation.OperationTypeQuery
	case hasResourceKind(op):
		return pmloperation.OperationTypeResourceOp
	case hasRoutineKind(op):
		return pmloperation.OperationTypeRoutine
	case hasAdminKind(op):
		return pmloperation.OperationTypeAdminOp
	default:
		return pmloperation.OperationTypeAdminOp
	}
}

func copyVariableMap(in map[string]compiler.Variable) map[string]compiler.Variable {
	out := make(map[string]compiler.Variable, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func copySignatureMap(in map[string]pmloperation.PMLOperationSignature) map[string]pmloperation.PMLOperationSignature {
	out := make(map[string]pmloperation.PMLOperationSignature, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func hasFunctionKind(op operation.Op) bool {
	marker, ok := any(op).(interface{ IsFunction() bool })
	return ok && marker.IsFunction()
}

func hasQueryKind(op operation.Op) bool {
	marker, ok := any(op).(interface{ IsQueryOperation() bool })
	return ok && marker.IsQueryOperation()
}

func hasResourceKind(op operation.Op) bool {
	marker, ok := any(op).(interface{ IsResourceOperation() bool })
	return ok && marker.IsResourceOperation()
}

func hasRoutineKind(op operation.Op) bool {
	marker, ok := any(op).(interface{ IsRoutine() bool })
	return ok && marker.IsRoutine()
}

func hasAdminKind(op operation.Op) bool {
	marker, ok := any(op).(interface{ IsAdminOperation() bool })
	return ok && marker.IsAdminOperation()
}
