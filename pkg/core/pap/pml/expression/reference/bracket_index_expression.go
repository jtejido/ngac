package reference

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
)

type BracketIndexExpression struct {
	baseExpr  expression.Expression
	indexExpr expression.Expression
	valueType typepkg.Type
}

func NewBracketIndexExpression(baseExpr, indexExpr expression.Expression, valueType typepkg.Type) BracketIndexExpression {
	return BracketIndexExpression{baseExpr: baseExpr, indexExpr: indexExpr, valueType: valueType}
}

func (e BracketIndexExpression) Type() typepkg.Type { return e.valueType }

func (e BracketIndexExpression) Execute(ctx *pmlcontext.ExecutionContext, pap pap.Runtime) (any, error) {
	baseValue, err := e.baseExpr.Execute(ctx, pap)
	if err != nil {
		return nil, err
	}
	indexValue, err := e.indexExpr.Execute(ctx, pap)
	if err != nil {
		return nil, err
	}
	if m, ok := baseValue.(map[any]any); ok {
		return m[indexValue], nil
	}
	if m, ok := baseValue.(map[string]any); ok {
		if key, ok := indexValue.(string); ok {
			return m[key], nil
		}
	}
	if m, ok := baseValue.(map[string]string); ok {
		if key, ok := indexValue.(string); ok {
			return m[key], nil
		}
	}
	return baseValue, nil
}

func (e BracketIndexExpression) ToFormattedString(indentLevel int) string {
	return e.baseExpr.ToFormattedString(indentLevel) + "[" + e.indexExpr.ToFormattedString(indentLevel) + "]"
}
func (e BracketIndexExpression) String() string { return e.ToFormattedString(0) }
func (e BracketIndexExpression) AsType(targetType typepkg.Type) (expression.Expression, error) {
	return expression.AsType(e, targetType)
}
