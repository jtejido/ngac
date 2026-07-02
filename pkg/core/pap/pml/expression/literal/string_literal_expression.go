package literal

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	pmlstatement "github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type StringLiteralExpression struct {
	value string
}

func NewStringLiteralExpression(value string) StringLiteralExpression {
	return StringLiteralExpression{value: value}
}

func (e StringLiteralExpression) Value() string      { return e.value }
func (e StringLiteralExpression) Type() typepkg.Type { return typepkg.STRING_TYPE }
func (e StringLiteralExpression) Execute(_ *pmlcontext.ExecutionContext, _ pap.Runtime) (any, error) {
	return e.value, nil
}
func (e StringLiteralExpression) ToFormattedString(indentLevel int) string {
	return pmlstatement.Indent(indentLevel) + fmt.Sprintf("\"%s\"", e.value)
}
func (e StringLiteralExpression) String() string { return e.ToFormattedString(0) }
func (e StringLiteralExpression) AsType(targetType typepkg.Type) (expression.Expression, error) {
	return expression.AsType(e, targetType)
}
