package literal

import (
	"fmt"
	"strings"

	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
)

type ArrayLiteralExpression struct {
	compiledExpressions []expression.Expression
	typ                 typepkg.ListType
}

func NewArrayLiteralExpression(compiledExpressions []expression.Expression, elementType typepkg.Type) ArrayLiteralExpression {
	return ArrayLiteralExpression{
		compiledExpressions: append([]expression.Expression{}, compiledExpressions...),
		typ:                 typepkg.ListOf(elementType),
	}
}

func (e ArrayLiteralExpression) CompiledExpressions() []expression.Expression {
	return append([]expression.Expression{}, e.compiledExpressions...)
}

func (e ArrayLiteralExpression) Type() typepkg.Type { return e.typ }

func (e ArrayLiteralExpression) Execute(ctx *pmlcontext.ExecutionContext, pap pap.Runtime) (any, error) {
	results := make([]any, 0, len(e.compiledExpressions))
	for _, expr := range e.compiledExpressions {
		value, err := expr.Execute(ctx, pap)
		if err != nil {
			return nil, err
		}
		cast, err := e.typ.ElementType().Cast(value)
		if err != nil {
			return nil, err
		}
		results = append(results, cast)
	}
	switch e.typ.ElementType().Name() {
	case typepkg.STRING_TYPE.Name():
		out := make([]string, 0, len(results))
		for _, item := range results {
			out = append(out, item.(string))
		}
		return out, nil
	case typepkg.LONG_TYPE.Name():
		out := make([]int64, 0, len(results))
		for _, item := range results {
			out = append(out, item.(int64))
		}
		return out, nil
	case typepkg.BOOLEAN_TYPE.Name():
		out := make([]bool, 0, len(results))
		for _, item := range results {
			out = append(out, item.(bool))
		}
		return out, nil
	default:
		return results, nil
	}
}

func (e ArrayLiteralExpression) ToFormattedString(_ int) string {
	parts := make([]string, 0, len(e.compiledExpressions))
	for _, expr := range e.compiledExpressions {
		parts = append(parts, expr.String())
	}
	return fmt.Sprintf("[%s]", strings.Join(parts, ", "))
}

func (e ArrayLiteralExpression) String() string { return e.ToFormattedString(0) }

func (e ArrayLiteralExpression) AsType(targetType typepkg.Type) (expression.Expression, error) {
	return expression.AsType(e, targetType)
}
