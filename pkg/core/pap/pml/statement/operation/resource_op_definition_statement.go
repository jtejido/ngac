package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	operationops "github.com/jtejido/ngac/pkg/core/pap/operation/operation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	pmlresource "github.com/jtejido/ngac/pkg/core/pap/pml/operation/resource"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type ResourceOpDefinitionStatement struct {
	OperationStatement
	operation *pmlresource.PMLStmtsResourceOperation
}

func NewResourceOpDefinitionStatement(op *pmlresource.PMLStmtsResourceOperation) ResourceOpDefinitionStatement {
	return ResourceOpDefinitionStatement{
		OperationStatement: NewOperationStatement(operationops.NewCreateOperationOp()),
		operation:          op,
	}
}

func (s ResourceOpDefinitionStatement) GetSignature() pmloperation.PMLOperationSignature {
	return s.operation.GetSignature()
}

func (s ResourceOpDefinitionStatement) GetOperation() coreop.Op {
	return s.operation
}

func (s ResourceOpDefinitionStatement) IsOperationDefinitionStatement() bool {
	return true
}

func (s ResourceOpDefinitionStatement) Execute(ctx any, pap any) (any, error) {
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

func (s ResourceOpDefinitionStatement) ToFormattedString(indentLevel int) string {
	return s.operation.ToFormattedString(indentLevel)
}

func (s ResourceOpDefinitionStatement) String() string {
	return s.ToFormattedString(0)
}
