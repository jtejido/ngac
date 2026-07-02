package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	obligationop "github.com/jtejido/ngac/pkg/core/pap/operation/obligation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
)

type DeleteObligationStatement struct {
	DeleteStatement
}

func NewDeleteObligationStatement(nameExpression expression.Expression, ifExists bool) DeleteObligationStatement {
	return DeleteObligationStatement{
		DeleteStatement: newDeleteStatement(NewOperationStatement(obligationop.NewDeleteObligationOp()), DeleteTypeObligation, nameExpression, ifExists),
	}
}

func (s DeleteObligationStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)

	return s.executeIfExists(execCtx, papInstance, func(papInstance pap.Runtime, name string) (bool, error) {
		return papInstance.Query().Obligations().ObligationExists(name)
	}, func() (any, error) {
		nameValue, err := s.nameExpression.Execute(execCtx, papInstance)
		if err != nil {
			return nil, err
		}
		argsValue := arg.NewArgs().PutUnchecked(coreop.NameParam, nameValue)
		return s.ExecutePrepared(execCtx, papInstance, argsValue)
	})
}
