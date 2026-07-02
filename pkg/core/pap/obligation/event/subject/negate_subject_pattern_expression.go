package subject

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
)

type NegateSubjectPatternExpression struct {
	SubjectPatternExpression
	subjectPattern any
}

func NewNegateSubjectPatternExpression(subjectPattern any) NegateSubjectPatternExpression {
	return NegateSubjectPatternExpression{subjectPattern: subjectPattern}
}

func (e NegateSubjectPatternExpression) SubjectPattern() any {
	return e.subjectPattern
}

func (e NegateSubjectPatternExpression) ToFormattedString(indentLevel int) string {
	if formatter, ok := e.subjectPattern.(interface{ ToFormattedString(int) string }); ok {
		return "!" + formatter.ToFormattedString(indentLevel)
	}
	return "!"
}

func (e NegateSubjectPatternExpression) String() string {
	return e.ToFormattedString(0)
}

func (e NegateSubjectPatternExpression) Matches(user obevent.EventContextUser, ctx *pmlcontext.ExecutionContext, runtime pap.Runtime) (bool, error) {
	matcher, ok := e.subjectPattern.(interface {
		Matches(obevent.EventContextUser, *pmlcontext.ExecutionContext, pap.Runtime) (bool, error)
	})
	if !ok {
		return false, nil
	}
	value, err := matcher.Matches(user, ctx, runtime)
	if err != nil {
		return false, err
	}
	return !value, nil
}
