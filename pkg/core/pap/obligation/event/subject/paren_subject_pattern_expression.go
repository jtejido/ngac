package subject

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
)

type ParenSubjectPatternExpression struct {
	SubjectPatternExpression
	expression any
}

func NewParenSubjectPatternExpression(expression any) ParenSubjectPatternExpression {
	return ParenSubjectPatternExpression{expression: expression}
}

func (e ParenSubjectPatternExpression) Expression() any {
	return e.expression
}

func (e ParenSubjectPatternExpression) ToFormattedString(indentLevel int) string {
	if formatter, ok := e.expression.(interface{ ToFormattedString(int) string }); ok {
		return "(" + formatter.ToFormattedString(indentLevel) + ")"
	}
	return "()"
}

func (e ParenSubjectPatternExpression) String() string {
	return e.ToFormattedString(0)
}

func (e ParenSubjectPatternExpression) Matches(user obevent.EventContextUser, ctx *pmlcontext.ExecutionContext, runtime pap.Runtime) (bool, error) {
	matcher, ok := e.expression.(interface {
		Matches(obevent.EventContextUser, *pmlcontext.ExecutionContext, pap.Runtime) (bool, error)
	})
	if !ok {
		return false, nil
	}
	return matcher.Matches(user, ctx, runtime)
}
