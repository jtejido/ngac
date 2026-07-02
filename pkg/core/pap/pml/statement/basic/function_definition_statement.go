package basic

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	operationops "github.com/jtejido/ngac/pkg/core/pap/operation/operation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	pmlfunc "github.com/jtejido/ngac/pkg/core/pap/pml/operation/basic"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type FunctionDefinitionStatement struct {
	BasicStatement
	operation.OperationStatement
	function *pmlfunc.PMLStmtsFunctionOperation
}

func NewFunctionDefinitionStatement(function *pmlfunc.PMLStmtsFunctionOperation) FunctionDefinitionStatement {
	return FunctionDefinitionStatement{
		OperationStatement: operation.NewOperationStatement(operationops.NewCreateOperationOp()),
		function:           function,
	}
}

func (s FunctionDefinitionStatement) GetSignature() pmloperation.PMLOperationSignature {
	return s.function.GetSignature()
}

func (s FunctionDefinitionStatement) GetOperation() coreop.Op {
	return s.function
}

func (s FunctionDefinitionStatement) IsOperationDefinitionStatement() bool {
	return true
}

func (s FunctionDefinitionStatement) Execute(ctx any, pap any) (any, error) {
	argsValue := arg.NewArgs().PutUnchecked(operationops.OperationParam, s.function)
	if _, err := s.OperationStatement.ExecutePrepared(ctx, pap, argsValue); err != nil {
		return nil, err
	}
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	if !execCtx.Scope().OperationExists(s.function.GetName()) {
		if err := execCtx.Scope().AddOperation(s.function.GetName(), s.function); err != nil {
			return nil, err
		}
	}
	return result.VoidResult{}, nil
}

func (s FunctionDefinitionStatement) ToFormattedString(indentLevel int) string {
	return s.function.ToFormattedString(indentLevel)
}

func (s FunctionDefinitionStatement) String() string {
	return s.ToFormattedString(0)
}
