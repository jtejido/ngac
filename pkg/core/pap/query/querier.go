package query

import "github.com/jtejido/ngac/pkg/core/pap/store"

type Querier struct {
	store store.PolicyStore
}

func NewQuerier(policyStore store.PolicyStore) Querier {
	return Querier{store: policyStore}
}

func (q Querier) Store() store.PolicyStore {
	return q.store
}
