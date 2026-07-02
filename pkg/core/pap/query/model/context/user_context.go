package context

import (
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
)

type UserContext interface {
	GetProcess() string
	ResolveNodeIDs(nodeLookup NodeLookup) ([]int64, error)
	ToEventContextUser(lookup NodeLookup) (event.EventContextUser, error)
	String() string
}
