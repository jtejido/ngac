package expression

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
)

type LogicalExpression struct {
	left  Expression
	right Expression
	isAnd bool
}

func NewLogicalExpression(left, right Expression, isAnd bool) LogicalExpression {
	return LogicalExpression{left: left, right: right, isAnd: isAnd}
}

func (e LogicalExpression) Type() typepkg.Type { return typepkg.BOOLEAN_TYPE }

func (e LogicalExpression) Execute(ctx *pmlcontext.ExecutionContext, pap pap.Runtime) (any, error) {
	leftValue, err := e.left.Execute(ctx, pap)
	if err != nil {
		return nil, err
	}
	rightValue, err := e.right.Execute(ctx, pap)
	if err != nil {
		return nil, err
	}
	if e.isAnd {
		return leftValue.(bool) && rightValue.(bool), nil
	}
	return leftValue.(bool) || rightValue.(bool), nil
}

func (e LogicalExpression) ToFormattedString(int) string {
	if e.isAnd {
		return e.left.String() + " && " + e.right.String()
	}
	return e.left.String() + " || " + e.right.String()
}
func (e LogicalExpression) String() string { return e.ToFormattedString(0) }
func (e LogicalExpression) AsType(targetType typepkg.Type) (Expression, error) {
	return AsType(e, targetType)
}
