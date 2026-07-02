package expression

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
)

type ParenExpression struct {
	expr Expression
}

func NewParenExpression(expr Expression) ParenExpression {
	return ParenExpression{expr: expr}
}

func (e ParenExpression) Type() typepkg.Type { return e.expr.Type() }

func (e ParenExpression) Execute(ctx *pmlcontext.ExecutionContext, pap pap.Runtime) (any, error) {
	return e.expr.Execute(ctx, pap)
}

func (e ParenExpression) ToFormattedString(int) string {
	return "(" + e.expr.ToFormattedString(0) + ")"
}
func (e ParenExpression) String() string { return e.ToFormattedString(0) }
func (e ParenExpression) AsType(targetType typepkg.Type) (Expression, error) {
	return AsType(e, targetType)
}
