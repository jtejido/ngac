package subject

import (
	"reflect"

	"github.com/jtejido/ngac/pkg/core/pap"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
)

type SubjectPattern struct {
	isAny                    bool
	explicit                 bool
	subjectPatternExpression any
}

func NewAnySubjectPattern() SubjectPattern {
	return SubjectPattern{isAny: true, explicit: true}
}

func NewSubjectPattern(subjectPatternExpression any) SubjectPattern {
	return SubjectPattern{
		isAny:                    false,
		explicit:                 true,
		subjectPatternExpression: subjectPatternExpression,
	}
}

func (p SubjectPattern) IsAny() bool {
	return p.isAny || (!p.explicit && p.subjectPatternExpression == nil)
}

func (p SubjectPattern) SubjectPatternExpression() any {
	return p.subjectPatternExpression
}

func (p SubjectPattern) ToFormattedString(indentLevel int) string {
	if p.IsAny() {
		return "any user"
	}
	if formatter, ok := p.subjectPatternExpression.(interface{ ToFormattedString(int) string }); ok {
		return formatter.ToFormattedString(indentLevel)
	}
	return ""
}

func (p SubjectPattern) String() string {
	return p.ToFormattedString(0)
}

func (p SubjectPattern) Matches(user obevent.EventContextUser, ctx *pmlcontext.ExecutionContext, runtime pap.Runtime) (bool, error) {
	if !user.IsUser() && len(user.Attrs) == 0 && user.Process == "" {
		return false, nil
	}
	return p.matchesInternal(user, ctx, runtime)
}

func (p SubjectPattern) matchesInternal(user obevent.EventContextUser, ctx *pmlcontext.ExecutionContext, runtime pap.Runtime) (bool, error) {
	if p.IsAny() {
		return true, nil
	}
	matcher, ok := p.subjectPatternExpression.(interface {
		Matches(obevent.EventContextUser, *pmlcontext.ExecutionContext, pap.Runtime) (bool, error)
	})
	if !ok {
		return false, nil
	}
	return matcher.Matches(user, ctx, runtime)
}

func (p SubjectPattern) Equal(other SubjectPattern) bool {
	return p.IsAny() == other.IsAny() && reflect.DeepEqual(p.subjectPatternExpression, other.subjectPatternExpression)
}
