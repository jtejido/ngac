package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	operationops "github.com/jtejido/ngac/pkg/core/pap/operation/operation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	pmlroutine "github.com/jtejido/ngac/pkg/core/pap/pml/operation/routine"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type RoutineDefinitionStatement struct {
	OperationStatement
	operation *pmlroutine.PMLStmtsRoutine
}

func NewRoutineDefinitionStatement(op *pmlroutine.PMLStmtsRoutine) RoutineDefinitionStatement {
	return RoutineDefinitionStatement{
		OperationStatement: NewOperationStatement(operationops.NewCreateOperationOp()),
		operation:          op,
	}
}

func (s RoutineDefinitionStatement) GetSignature() pmloperation.PMLOperationSignature {
	return s.operation.GetSignature()
}

func (s RoutineDefinitionStatement) GetOperation() coreop.Op {
	return s.operation
}

func (s RoutineDefinitionStatement) IsOperationDefinitionStatement() bool {
	return true
}

func (s RoutineDefinitionStatement) Execute(ctx any, pap any) (any, error) {
	argsValue := arg.NewArgs().PutUnchecked(operationops.OperationParam, s.operation)
	if _, err := s.OperationStatement.ExecutePrepared(ctx, pap, argsValue); err != nil {
		return nil, err
	}

	execCtx := ctx.(*pmlcontext.ExecutionContext)
	if !execCtx.Scope().OperationExists(s.operation.GetName()) {
		if err := execCtx.Scope().AddOperation(s.operation.GetName(), s.operation); err != nil {
			return nil, err
		}
	}

	return result.VoidResult{}, nil
}

func (s RoutineDefinitionStatement) ToFormattedString(indentLevel int) string {
	return s.operation.ToFormattedString(indentLevel)
}

func (s RoutineDefinitionStatement) String() string {
	return s.ToFormattedString(0)
}
