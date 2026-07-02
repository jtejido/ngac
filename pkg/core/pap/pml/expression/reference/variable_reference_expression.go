package reference

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
)

type VariableReferenceExpression struct {
	varName string
	typ     typepkg.Type
}

func NewVariableReferenceExpression(varName string, typ typepkg.Type) VariableReferenceExpression {
	return VariableReferenceExpression{varName: varName, typ: typ}
}

func (e VariableReferenceExpression) Type() typepkg.Type { return e.typ }

func (e VariableReferenceExpression) Execute(ctx *pmlcontext.ExecutionContext, _ pap.Runtime) (any, error) {
	return ctx.Scope().GetVariable(e.varName)
}

func (e VariableReferenceExpression) ToFormattedString(int) string { return e.varName }
func (e VariableReferenceExpression) String() string               { return e.varName }
func (e VariableReferenceExpression) AsType(targetType typepkg.Type) (expression.Expression, error) {
	return expression.AsType(e, targetType)
}
