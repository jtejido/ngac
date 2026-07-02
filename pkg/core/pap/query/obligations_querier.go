package query

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type ObligationsQuerier struct {
	Querier
}

func NewObligationsQuerier(policyStore store.PolicyStore) ObligationsQuerier {
	return ObligationsQuerier{Querier: NewQuerier(policyStore)}
}

func (q ObligationsQuerier) GetObligation(name string) (*obligation.Obligation, error) {
	exists, err := q.ObligationExists(name)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, exception.NewObligationDoesNotExistException(name)
	}
	return q.store.Obligations().GetObligation(name)
}

func (q ObligationsQuerier) GetObligations() ([]obligation.Obligation, error) {
	return q.store.Obligations().GetObligations()
}

func (q ObligationsQuerier) ObligationExists(name string) (bool, error) {
	return q.store.Obligations().ObligationExists(name)
}

func (q ObligationsQuerier) GetObligationsWithAuthor(author policyctx.NodeUserContext) ([]obligation.Obligation, error) {
	return q.store.Obligations().GetObligationsWithAuthor(author)
}
