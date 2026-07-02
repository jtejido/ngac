package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	operationops "github.com/jtejido/ngac/pkg/core/pap/operation/operation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
)

type DeleteOperationStatement struct {
	DeleteStatement
}

func NewDeleteOperationStatement(nameExpression expression.Expression, ifExists bool) DeleteOperationStatement {
	return DeleteOperationStatement{
		DeleteStatement: newDeleteStatement(NewOperationStatement(operationops.NewDeleteOperationOp()), DeleteTypeOperation, nameExpression, ifExists),
	}
}

func (s DeleteOperationStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)

	return s.executeIfExists(execCtx, papInstance, func(papInstance pap.Runtime, name string) (bool, error) {
		return papInstance.Query().Operations().OperationExists(name)
	}, func() (any, error) {
		nameValue, err := s.nameExpression.Execute(execCtx, papInstance)
		if err != nil {
			return nil, err
		}
		argsValue := arg.NewArgs().PutUnchecked(coreop.NameParam, nameValue)
		return s.ExecutePrepared(execCtx, papInstance, argsValue)
	})
}
