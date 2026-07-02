package reference

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
)

type DotIndexExpression struct {
	baseExpr  expression.Expression
	key       string
	valueType typepkg.Type
}

func NewDotIndexExpression(baseExpr expression.Expression, key string, valueType typepkg.Type) DotIndexExpression {
	return DotIndexExpression{baseExpr: baseExpr, key: key, valueType: valueType}
}

func (e DotIndexExpression) Type() typepkg.Type { return e.valueType }

func (e DotIndexExpression) Execute(ctx *pmlcontext.ExecutionContext, pap pap.Runtime) (any, error) {
	baseValue, err := e.baseExpr.Execute(ctx, pap)
	if err != nil {
		return nil, err
	}
	if m, ok := baseValue.(map[any]any); ok {
		return m[e.key], nil
	}
	if m, ok := baseValue.(map[string]any); ok {
		return m[e.key], nil
	}
	if m, ok := baseValue.(map[string]string); ok {
		return m[e.key], nil
	}
	return baseValue, nil
}

func (e DotIndexExpression) ToFormattedString(indentLevel int) string {
	return e.baseExpr.ToFormattedString(indentLevel) + "." + e.key
}
func (e DotIndexExpression) String() string { return e.ToFormattedString(0) }
func (e DotIndexExpression) AsType(targetType typepkg.Type) (expression.Expression, error) {
	return expression.AsType(e, targetType)
}
