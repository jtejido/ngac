package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	operationops "github.com/jtejido/ngac/pkg/core/pap/operation/operation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmladmin "github.com/jtejido/ngac/pkg/core/pap/pml/operation/admin"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type AdminOpDefinitionStatement struct {
	OperationStatement
	operation *pmladmin.PMLStmtsAdminOperation
}

func NewAdminOpDefinitionStatement(op *pmladmin.PMLStmtsAdminOperation) AdminOpDefinitionStatement {
	return AdminOpDefinitionStatement{
		OperationStatement: NewOperationStatement(operationops.NewCreateOperationOp()),
		operation:          op,
	}
}

func (s AdminOpDefinitionStatement) GetSignature() pmloperation.PMLOperationSignature {
	return s.operation.GetSignature()
}

func (s AdminOpDefinitionStatement) GetOperation() coreop.Op {
	return s.operation
}

func (s AdminOpDefinitionStatement) IsOperationDefinitionStatement() bool {
	return true
}

func (s AdminOpDefinitionStatement) Execute(ctx any, pap any) (any, error) {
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

func (s AdminOpDefinitionStatement) ToFormattedString(indentLevel int) string {
	return s.operation.ToFormattedString(indentLevel)
}

func (s AdminOpDefinitionStatement) String() string {
	return s.ToFormattedString(0)
}
