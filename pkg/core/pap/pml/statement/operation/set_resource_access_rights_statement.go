package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	operationops "github.com/jtejido/ngac/pkg/core/pap/operation/operation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type SetResourceAccessRightsStatement struct {
	OperationStatement
	arsExpr expression.Expression
}

func NewSetResourceAccessRightsStatement(arsExpr expression.Expression) SetResourceAccessRightsStatement {
	return SetResourceAccessRightsStatement{
		OperationStatement: NewOperationStatement(operationops.NewSetResourceAccessRightsOp()),
		arsExpr:            arsExpr,
	}
}

func (s SetResourceAccessRightsStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	arsetValue, err := s.arsExpr.Execute(execCtx, papValue.(pap.Runtime))
	if err != nil {
		return nil, err
	}

	argsValue := arg.NewArgs().PutUnchecked(coreop.ARSetParam, arsetValue)
	return s.ExecutePrepared(execCtx, papValue, argsValue)
}

func (s SetResourceAccessRightsStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + "set resource access rights " + s.arsExpr.String()
}

func (s SetResourceAccessRightsStatement) String() string {
	return s.ToFormattedString(0)
}
