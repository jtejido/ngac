package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	operationops "github.com/jtejido/ngac/pkg/core/pap/operation/operation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	pmlquery "github.com/jtejido/ngac/pkg/core/pap/pml/operation/query"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type QueryOperationDefinitionStatement struct {
	OperationStatement
	operation *pmlquery.PMLStmtsQueryOperation
}

func NewQueryOperationDefinitionStatement(op *pmlquery.PMLStmtsQueryOperation) QueryOperationDefinitionStatement {
	return QueryOperationDefinitionStatement{
		OperationStatement: NewOperationStatement(operationops.NewCreateOperationOp()),
		operation:          op,
	}
}

func (s QueryOperationDefinitionStatement) GetSignature() pmloperation.PMLOperationSignature {
	return s.operation.GetSignature()
}

func (s QueryOperationDefinitionStatement) GetOperation() coreop.Op {
	return s.operation
}

func (s QueryOperationDefinitionStatement) IsOperationDefinitionStatement() bool {
	return true
}

func (s QueryOperationDefinitionStatement) Execute(ctx any, pap any) (any, error) {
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

func (s QueryOperationDefinitionStatement) ToFormattedString(indentLevel int) string {
	return s.operation.ToFormattedString(indentLevel)
}

func (s QueryOperationDefinitionStatement) String() string {
	return s.ToFormattedString(0)
}
