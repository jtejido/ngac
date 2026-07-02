package expression

import (
	"reflect"

	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
)

type EqualsExpression struct {
	left     Expression
	right    Expression
	isEquals bool
}

func NewEqualsExpression(left, right Expression, isEquals bool) EqualsExpression {
	return EqualsExpression{left: left, right: right, isEquals: isEquals}
}

func (e EqualsExpression) Type() typepkg.Type { return typepkg.BOOLEAN_TYPE }

func (e EqualsExpression) Execute(ctx *pmlcontext.ExecutionContext, pap pap.Runtime) (any, error) {
	leftValue, err := e.left.Execute(ctx, pap)
	if err != nil {
		return nil, err
	}
	rightValue, err := e.right.Execute(ctx, pap)
	if err != nil {
		return nil, err
	}
	return e.isEquals == reflect.DeepEqual(leftValue, rightValue), nil
}

func (e EqualsExpression) ToFormattedString(int) string {
	if e.isEquals {
		return e.left.String() + " == " + e.right.String()
	}
	return e.left.String() + " != " + e.right.String()
}
func (e EqualsExpression) String() string { return e.ToFormattedString(0) }
func (e EqualsExpression) AsType(targetType typepkg.Type) (Expression, error) {
	return AsType(e, targetType)
}
