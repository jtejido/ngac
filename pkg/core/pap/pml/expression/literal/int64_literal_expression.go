package literal

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	pmlstatement "github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type Int64LiteralExpression struct {
	value int64
}

func NewInt64LiteralExpression(value int64) Int64LiteralExpression {
	return Int64LiteralExpression{value: value}
}

func (e Int64LiteralExpression) Value() int64       { return e.value }
func (e Int64LiteralExpression) Type() typepkg.Type { return typepkg.LONG_TYPE }
func (e Int64LiteralExpression) Execute(_ *pmlcontext.ExecutionContext, _ pap.Runtime) (any, error) {
	return e.value, nil
}
func (e Int64LiteralExpression) ToFormattedString(indentLevel int) string {
	return pmlstatement.Indent(indentLevel) + fmt.Sprintf("%d", e.value)
}
func (e Int64LiteralExpression) String() string { return e.ToFormattedString(0) }
func (e Int64LiteralExpression) AsType(targetType typepkg.Type) (expression.Expression, error) {
	return expression.AsType(e, targetType)
}
