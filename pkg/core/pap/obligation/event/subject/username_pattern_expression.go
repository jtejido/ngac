package subject

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
)

type UsernamePatternExpression struct {
	SubjectPatternExpression
	user expression.Expression
}

func NewUsernamePatternExpression(user expression.Expression) UsernamePatternExpression {
	return UsernamePatternExpression{user: user}
}

func (e UsernamePatternExpression) User() expression.Expression {
	return e.user
}

func (e UsernamePatternExpression) ToFormattedString(indentLevel int) string {
	return "user " + e.user.ToFormattedString(indentLevel)
}

func (e UsernamePatternExpression) String() string {
	return e.ToFormattedString(0)
}

func (e UsernamePatternExpression) Matches(user obevent.EventContextUser, ctx *pmlcontext.ExecutionContext, runtime pap.Runtime) (bool, error) {
	value, err := e.user.Execute(ctx, runtime)
	if err != nil {
		return false, err
	}
	return user.Name == value.(string), nil
}
