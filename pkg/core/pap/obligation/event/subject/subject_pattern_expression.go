package subject

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
)

type SubjectPatternExpression struct{}

func (SubjectPatternExpression) Matches(_ obevent.EventContextUser, _ *pmlcontext.ExecutionContext, _ pap.Runtime) (bool, error) {
	return false, nil
}
