package pap

import (
	memstore "github.com/jtejido/ngac/pkg/core/impl/memory/pap/store"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
)

type MemoryPAP struct {
	*corepap.PAP
	Store *memstore.MemoryPolicyStore
}

func New() (*MemoryPAP, error) {
	return NewWithStore(memstore.NewMemoryPolicyStore())
}

func NewWithStore(store *memstore.MemoryPolicyStore) (*MemoryPAP, error) {
	pap, err := corepap.NewPAPWithStore(store)
	if err != nil {
		return nil, err
	}
	return &MemoryPAP{
		PAP:   pap,
		Store: store,
	}, nil
}

func (p *MemoryPAP) CorePAP() *corepap.PAP {
	return p.PAP
}
