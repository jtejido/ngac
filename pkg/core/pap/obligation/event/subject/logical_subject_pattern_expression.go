package subject

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
)

type LogicalSubjectPatternExpression struct {
	SubjectPatternExpression
	left  any
	right any
	isAnd bool
}

func NewLogicalSubjectPatternExpression(left, right any, isAnd bool) LogicalSubjectPatternExpression {
	return LogicalSubjectPatternExpression{left: left, right: right, isAnd: isAnd}
}

func (e LogicalSubjectPatternExpression) Left() any {
	return e.left
}

func (e LogicalSubjectPatternExpression) Right() any {
	return e.right
}

func (e LogicalSubjectPatternExpression) IsAnd() bool {
	return e.isAnd
}

func (e LogicalSubjectPatternExpression) ToFormattedString(indentLevel int) string {
	left := ""
	if formatter, ok := e.left.(interface{ ToFormattedString(int) string }); ok {
		left = formatter.ToFormattedString(indentLevel)
	}
	right := ""
	if formatter, ok := e.right.(interface{ ToFormattedString(int) string }); ok {
		right = formatter.ToFormattedString(indentLevel)
	}
	if e.isAnd {
		return left + " && " + right
	}
	return left + " || " + right
}

func (e LogicalSubjectPatternExpression) String() string {
	return e.ToFormattedString(0)
}

func (e LogicalSubjectPatternExpression) Matches(user obevent.EventContextUser, ctx *pmlcontext.ExecutionContext, runtime pap.Runtime) (bool, error) {
	left, ok := e.left.(interface {
		Matches(obevent.EventContextUser, *pmlcontext.ExecutionContext, pap.Runtime) (bool, error)
	})
	if !ok {
		return false, nil
	}
	right, ok := e.right.(interface {
		Matches(obevent.EventContextUser, *pmlcontext.ExecutionContext, pap.Runtime) (bool, error)
	})
	if !ok {
		return false, nil
	}
	leftValue, err := left.Matches(user, ctx, runtime)
	if err != nil {
		return false, err
	}
	if e.isAnd {
		if !leftValue {
			return false, nil
		}
		return right.Matches(user, ctx, runtime)
	}
	if leftValue {
		return true, nil
	}
	return right.Matches(user, ctx, runtime)
}
