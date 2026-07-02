package basic

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type VariableAssignmentStatement struct {
	BasicStatement
	id         string
	isPlus     bool
	expression expression.Expression
}

func NewVariableAssignmentStatement(id string, isPlus bool, expr expression.Expression) VariableAssignmentStatement {
	return VariableAssignmentStatement{id: id, isPlus: isPlus, expression: expr}
}

func (s VariableAssignmentStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)
	value, err := s.expression.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	if s.isPlus {
		existing, err := execCtx.Scope().GetVariable(s.id)
		if err != nil {
			return nil, err
		}
		value = fmt.Sprintf("%v%v", existing, value)
	}
	execCtx.Scope().UpdateVariable(s.id, value)
	return result.VoidResult{}, nil
}

func (s VariableAssignmentStatement) ToFormattedString(indentLevel int) string {
	operator := " = "
	if s.isPlus {
		operator = " += "
	}
	return statement.Indent(indentLevel) + s.id + operator + s.expression.String()
}

func (s VariableAssignmentStatement) String() string {
	return s.ToFormattedString(0)
}
