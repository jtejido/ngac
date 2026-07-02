package modification

import (
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	obligationop "github.com/jtejido/ngac/pkg/core/pap/operation/obligation"
	"github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type ObligationsModificationAdjudicator struct {
	exec       OperationExecutor
	graphQuery query.GraphQuery
}

func NewObligationsModificationAdjudicator(executor OperationExecutor, graphQuery query.GraphQuery) ObligationsModificationAdjudicator {
	return ObligationsModificationAdjudicator{exec: executor, graphQuery: graphQuery}
}

func (m ObligationsModificationAdjudicator) CreateObligation(author policyctx.NodeUserContext, name string, eventPattern event.EventPattern, obligationResponse response.ObligationResponse) error {
	ids, err := author.ResolveNodeIDs(m.graphQuery)
	if err != nil {
		return err
	}
	_, err = m.exec(obligationop.NewCreateObligationOp(), map[string]any{
		"author":              ids[0],
		"name":                name,
		"event_pattern":       eventPattern,
		"obligation_response": obligationResponse,
	})
	return err
}

func (m ObligationsModificationAdjudicator) DeleteObligation(name string) error {
	_, err := m.exec(obligationop.NewDeleteObligationOp(), map[string]any{"name": name})
	return err
}
