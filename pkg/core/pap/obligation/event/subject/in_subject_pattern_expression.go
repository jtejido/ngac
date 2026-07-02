package subject

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
)

type InSubjectPatternExpression struct {
	SubjectPatternExpression
	container expression.Expression
}

func NewInSubjectPatternExpression(container expression.Expression) InSubjectPatternExpression {
	return InSubjectPatternExpression{container: container}
}

func (e InSubjectPatternExpression) Container() expression.Expression {
	return e.container
}

func (e InSubjectPatternExpression) ToFormattedString(indentLevel int) string {
	return "user in " + e.container.ToFormattedString(indentLevel)
}

func (e InSubjectPatternExpression) String() string {
	return e.ToFormattedString(0)
}

func (e InSubjectPatternExpression) Matches(user obevent.EventContextUser, ctx *pmlcontext.ExecutionContext, runtime pap.Runtime) (bool, error) {
	containerName, err := e.container.Execute(ctx, runtime)
	if err != nil {
		return false, err
	}
	containerID, err := runtime.Query().Graph().GetNodeID(containerName.(string))
	if err != nil {
		return false, err
	}
	if user.IsUser() {
		userID, err := runtime.Query().Graph().GetNodeID(user.Name)
		if err != nil {
			return false, err
		}
		return runtime.Query().Graph().IsAscendant(userID, containerID)
	}
	for _, attr := range user.Attrs {
		if attr == containerName.(string) {
			return true, nil
		}
	}
	return false, nil
}
