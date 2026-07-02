package basic

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type ReturnStatement struct {
	BasicStatement
	expr expression.Expression
}

func NewReturnStatement(expr expression.Expression) ReturnStatement {
	return ReturnStatement{expr: expr}
}

func (s ReturnStatement) Expression() expression.Expression {
	return s.expr
}

func (s ReturnStatement) MatchesReturnType(match typepkg.Type) bool {
	if s.expr == nil {
		return match.Equals(typepkg.VOID_TYPE)
	}
	return s.expr.Type().IsCastableTo(match) || s.expr.Type().Name() == match.Name()
}

func (s ReturnStatement) Execute(ctx any, papValue any) (any, error) {
	if s.expr == nil {
		return result.NewReturnResult(nil), nil
	}
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)
	value, err := s.expr.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	return result.NewReturnResult(value), nil
}

func (s ReturnStatement) ToFormattedString(indentLevel int) string {
	if s.expr == nil {
		return statement.Indent(indentLevel) + "return"
	}
	return statement.Indent(indentLevel) + "return " + s.expr.String()
}

func (s ReturnStatement) String() string {
	return s.ToFormattedString(0)
}
