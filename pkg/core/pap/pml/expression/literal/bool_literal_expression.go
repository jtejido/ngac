package literal

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	pmlstatement "github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type BoolLiteralExpression struct {
	value bool
}

func NewBoolLiteralExpression(value bool) BoolLiteralExpression {
	return BoolLiteralExpression{value: value}
}

func (e BoolLiteralExpression) Value() bool        { return e.value }
func (e BoolLiteralExpression) Type() typepkg.Type { return typepkg.BOOLEAN_TYPE }
func (e BoolLiteralExpression) Execute(_ *pmlcontext.ExecutionContext, _ pap.Runtime) (any, error) {
	return e.value, nil
}
func (e BoolLiteralExpression) ToFormattedString(indentLevel int) string {
	return pmlstatement.Indent(indentLevel) + fmt.Sprintf("%t", e.value)
}
func (e BoolLiteralExpression) String() string { return e.ToFormattedString(0) }
func (e BoolLiteralExpression) AsType(targetType typepkg.Type) (expression.Expression, error) {
	return expression.AsType(e, targetType)
}
