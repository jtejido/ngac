package expression

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
)

type PlusExpression struct {
	left  Expression
	right Expression
}

func NewPlusExpression(left, right Expression) PlusExpression {
	return PlusExpression{left: left, right: right}
}

func (e PlusExpression) Type() typepkg.Type { return typepkg.STRING_TYPE }

func (e PlusExpression) Execute(ctx *pmlcontext.ExecutionContext, pap pap.Runtime) (any, error) {
	leftValue, err := e.left.Execute(ctx, pap)
	if err != nil {
		return nil, err
	}
	rightValue, err := e.right.Execute(ctx, pap)
	if err != nil {
		return nil, err
	}
	return leftValue.(string) + rightValue.(string), nil
}

func (e PlusExpression) ToFormattedString(int) string {
	return e.left.String() + " + " + e.right.String()
}
func (e PlusExpression) String() string { return e.ToFormattedString(0) }
func (e PlusExpression) AsType(targetType typepkg.Type) (Expression, error) {
	return AsType(e, targetType)
}
