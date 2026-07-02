package expression

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
)

type NegatedExpression struct {
	expr Expression
}

func NewNegatedExpression(expr Expression) NegatedExpression {
	return NegatedExpression{expr: expr}
}

func (e NegatedExpression) Type() typepkg.Type { return typepkg.BOOLEAN_TYPE }

func (e NegatedExpression) Execute(ctx *pmlcontext.ExecutionContext, pap pap.Runtime) (any, error) {
	value, err := e.expr.Execute(ctx, pap)
	if err != nil {
		return nil, err
	}
	return !value.(bool), nil
}

func (e NegatedExpression) ToFormattedString(int) string { return "!" + e.expr.String() }
func (e NegatedExpression) String() string               { return e.ToFormattedString(0) }
func (e NegatedExpression) AsType(targetType typepkg.Type) (Expression, error) {
	return AsType(e, targetType)
}
