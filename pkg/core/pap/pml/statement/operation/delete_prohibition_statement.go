package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	prohibitionop "github.com/jtejido/ngac/pkg/core/pap/operation/prohibition"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
)

type DeleteProhibitionStatement struct {
	DeleteStatement
}

func NewDeleteProhibitionStatement(nameExpression expression.Expression, ifExists bool) DeleteProhibitionStatement {
	return DeleteProhibitionStatement{
		DeleteStatement: newDeleteStatement(NewOperationStatement(prohibitionop.NewDeleteProhibitionOp()), DeleteTypeProhibition, nameExpression, ifExists),
	}
}

func (s DeleteProhibitionStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)

	return s.executeIfExists(execCtx, papInstance, func(papInstance pap.Runtime, name string) (bool, error) {
		return papInstance.Query().Prohibitions().ProhibitionExists(name)
	}, func() (any, error) {
		nameValue, err := s.nameExpression.Execute(execCtx, papInstance)
		if err != nil {
			return nil, err
		}
		argsValue := arg.NewArgs().
			PutUnchecked(coreop.NameParam, nameValue).
			PutUnchecked(prohibitionop.NodeIDParam, int64(0)).
			PutUnchecked(prohibitionop.InclusionSetParam, []int64{}).
			PutUnchecked(prohibitionop.ExclusionSetParam, []int64{})
		return s.ExecutePrepared(execCtx, papInstance, argsValue)
	})
}
