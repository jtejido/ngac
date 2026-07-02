package subject

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
)

type ProcessSubjectPatternExpression struct {
	SubjectPatternExpression
	process expression.Expression
}

func NewProcessSubjectPatternExpression(process expression.Expression) ProcessSubjectPatternExpression {
	return ProcessSubjectPatternExpression{process: process}
}

func (e ProcessSubjectPatternExpression) Process() expression.Expression {
	return e.process
}

func (e ProcessSubjectPatternExpression) ToFormattedString(indentLevel int) string {
	return "process " + e.process.ToFormattedString(indentLevel)
}

func (e ProcessSubjectPatternExpression) String() string {
	return e.ToFormattedString(0)
}

func (e ProcessSubjectPatternExpression) Matches(user obevent.EventContextUser, ctx *pmlcontext.ExecutionContext, runtime pap.Runtime) (bool, error) {
	value, err := e.process.Execute(ctx, runtime)
	if err != nil {
		return false, err
	}
	return user.Process == value.(string), nil
}
