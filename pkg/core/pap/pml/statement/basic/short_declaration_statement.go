package basic

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type ShortDeclarationStatement struct {
	BasicStatement
	id         string
	expression expression.Expression
}

func NewShortDeclarationStatement(id string, expr expression.Expression) ShortDeclarationStatement {
	return ShortDeclarationStatement{id: id, expression: expr}
}

func (s ShortDeclarationStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)
	value, err := s.expression.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	if err := execCtx.Scope().AddVariable(s.id, value); err != nil {
		return nil, err
	}
	return result.VoidResult{}, nil
}

func (s ShortDeclarationStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + s.id + " := " + s.expression.String()
}

func (s ShortDeclarationStatement) String() string {
	return s.ToFormattedString(0)
}
