package event

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type EventContext struct {
	user   obevent.EventContextUser
	opName string
	args   map[string]any
}

func NewEventContext(user obevent.EventContextUser, opName string, args map[string]any) EventContext {
	cloned := make(map[string]any, len(args))
	for k, v := range args {
		cloned[k] = v
	}
	return EventContext{user: user, opName: opName, args: cloned}
}

func (e EventContext) User() obevent.EventContextUser {
	return e.user
}

func (e EventContext) OpName() string {
	return e.opName
}

func (e EventContext) Args() map[string]any {
	cloned := make(map[string]any, len(e.args))
	for k, v := range e.args {
		cloned[k] = v
	}
	return cloned
}

func (e EventContext) ToMap() map[string]any {
	return map[string]any{
		"user":    e.user.Name,
		"attrs":   append([]string{}, e.user.Attrs...),
		"process": e.user.Process,
		"opName":  e.opName,
		"args":    e.Args(),
	}
}

func EventContextFromUserContext(p pap.Runtime, userCtx policyctx.UserContext, opName string, args map[string]any) (EventContext, error) {
	user, err := userCtx.ToEventContextUser(p.Query().Graph())
	if err != nil {
		return EventContext{}, err
	}
	return NewEventContext(user, opName, args), nil
}
