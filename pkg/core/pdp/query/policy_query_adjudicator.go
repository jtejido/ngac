package query

import (
	papquery "github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp/adjudication"
)

type PolicyQueryAdjudicator struct {
	access       AccessQueryAdjudicator
	graph        GraphQueryAdjudicator
	prohibitions ProhibitionsQueryAdjudicator
	obligations  ObligationsQueryAdjudicator
	operations   OperationsQueryAdjudicator
	selfAccess   SelfAccessQueryAdjudicator
}

func NewPolicyQueryAdjudicator(pap adjudication.PolicyQueryProvider, userCtx policyctx.UserContext) PolicyQueryAdjudicator {
	access := NewAccessQueryAdjudicator(pap, userCtx)
	return PolicyQueryAdjudicator{
		access:       access,
		graph:        NewGraphQueryAdjudicator(pap, userCtx),
		prohibitions: NewProhibitionsQueryAdjudicator(pap, userCtx),
		obligations:  NewObligationsQueryAdjudicator(pap, userCtx),
		operations:   NewOperationsQueryAdjudicator(pap, userCtx),
		selfAccess:   NewSelfAccessQueryAdjudicator(access, userCtx),
	}
}

func (p PolicyQueryAdjudicator) Access() papquery.AccessQuery {
	return p.access
}

func (p PolicyQueryAdjudicator) Graph() papquery.GraphQuery {
	return p.graph
}

func (p PolicyQueryAdjudicator) Prohibitions() papquery.ProhibitionsQuery {
	return p.prohibitions
}

func (p PolicyQueryAdjudicator) Obligations() papquery.ObligationsQuery {
	return p.obligations
}

func (p PolicyQueryAdjudicator) Operations() papquery.OperationsQuery {
	return p.operations
}
