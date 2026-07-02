package modification

import (
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type ObligationsModification interface {
	CreateObligation(author policyctx.NodeUserContext, name string, eventPattern event.EventPattern, obligationResponse response.ObligationResponse) error
	DeleteObligation(name string) error
}
