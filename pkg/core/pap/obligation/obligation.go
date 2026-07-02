package obligation

import (
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type Obligation struct {
	author       policyctx.NodeUserContext
	name         string
	eventPattern event.EventPattern
	resp         response.ObligationResponse
}

func NewObligation(author policyctx.NodeUserContext, name string, eventPattern event.EventPattern, resp response.ObligationResponse) Obligation {
	return Obligation{author: author, name: name, eventPattern: eventPattern, resp: resp}
}

func (o Obligation) Author() policyctx.NodeUserContext     { return o.author }
func (o Obligation) Name() string                          { return o.name }
func (o Obligation) EventPattern() event.EventPattern      { return o.eventPattern }
func (o Obligation) Response() response.ObligationResponse { return o.resp }
