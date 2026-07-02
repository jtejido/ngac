package basic

import (
	"strings"

	"github.com/jtejido/ngac/pkg/core/pap"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type VariableDeclaration struct {
	id         string
	expression expression.Expression
}

func NewVariableDeclaration(id string, expr expression.Expression) VariableDeclaration {
	return VariableDeclaration{id: id, expression: expr}
}

func (d VariableDeclaration) ID() string {
	return d.id
}

func (d VariableDeclaration) Expression() expression.Expression {
	return d.expression
}

type VariableDeclarationStatement struct {
	BasicStatement
	declarations []VariableDeclaration
}

func NewVariableDeclarationStatement(declarations []VariableDeclaration) VariableDeclarationStatement {
	return VariableDeclarationStatement{declarations: append([]VariableDeclaration{}, declarations...)}
}

func (s VariableDeclarationStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)
	for _, declaration := range s.declarations {
		value, err := declaration.expression.Execute(execCtx, papInstance)
		if err != nil {
			return nil, err
		}
		execCtx.Scope().UpdateVariable(declaration.id, value)
	}
	return result.VoidResult{}, nil
}

func (s VariableDeclarationStatement) ToFormattedString(indentLevel int) string {
	var builder strings.Builder
	builder.WriteString(statement.Indent(indentLevel))
	builder.WriteString("var (\n")
	for _, declaration := range s.declarations {
		builder.WriteString(statement.Indent(indentLevel + 1))
		builder.WriteString(declaration.id)
		builder.WriteString(" = ")
		builder.WriteString(declaration.expression.String())
		builder.WriteByte('\n')
	}
	builder.WriteString(statement.Indent(indentLevel))
	builder.WriteByte(')')
	return builder.String()
}

func (s VariableDeclarationStatement) String() string {
	return s.ToFormattedString(0)
}
