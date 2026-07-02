package pml

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
)

func BuildArrayLiteral(values ...string) literal.ArrayLiteralExpression {
	compiled := make([]expression.Expression, 0, len(values))
	for _, value := range values {
		compiled = append(compiled, literal.NewStringLiteralExpression(value))
	}
	return literal.NewArrayLiteralExpression(compiled, typepkg.STRING_TYPE)
}

func BuildMapLiteral(kv ...string) literal.MapLiteralExpression {
	compiled := make(map[expression.Expression]expression.Expression, len(kv)/2)
	for i := 0; i < len(kv); i += 2 {
		compiled[literal.NewStringLiteralExpression(kv[i])] = literal.NewStringLiteralExpression(kv[i+1])
	}
	return literal.NewMapLiteralExpression(compiled, typepkg.STRING_TYPE, typepkg.STRING_TYPE)
}
