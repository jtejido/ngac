package store

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type MemoryObligationsStore struct {
	MemoryStore
}

func NewMemoryObligationsStore(policy *MemoryPolicy, tx *MemoryTx, txCmdTracker *TxCmdTracker) *MemoryObligationsStore {
	return &MemoryObligationsStore{MemoryStore: NewMemoryStore(policy, tx, txCmdTracker)}
}

func (s *MemoryObligationsStore) CreateObligation(author policyctx.NodeUserContext, name string, eventPattern event.EventPattern, obligationResponse response.ObligationResponse) error {
	ob := obligation.NewObligation(author, name, eventPattern, obligationResponse)
	s.policy.obligations = append(s.policy.obligations, ob)
	s.txCmdTracker.TrackOp(*s.tx, CreateObligationTxCmd{obligation: ob})
	return nil
}

func (s *MemoryObligationsStore) GetObligations() ([]obligation.Obligation, error) {
	return append([]obligation.Obligation{}, s.policy.obligations...), nil
}

func (s *MemoryObligationsStore) ObligationExists(name string) (bool, error) {
	for _, o := range s.policy.obligations {
		if o.Name() == name {
			return true, nil
		}
	}
	return false, nil
}

func (s *MemoryObligationsStore) GetObligation(name string) (*obligation.Obligation, error) {
	for _, ob := range s.policy.obligations {
		if ob.Name() == name {
			cp := ob
			return &cp, nil
		}
	}
	return nil, exception.NewObligationDoesNotExistException(name)
}

func (s *MemoryObligationsStore) GetObligationsWithAuthor(authorCtx policyctx.NodeUserContext) ([]obligation.Obligation, error) {
	obls := []obligation.Obligation{}
	for _, ob := range s.policy.obligations {
		if ob.Author() == authorCtx {
			obls = append(obls, ob)
		}
	}
	return obls, nil
}

func (s *MemoryObligationsStore) DeleteObligation(name string) error {
	old, err := s.GetObligation(name)
	if err != nil {
		return err
	}
	filtered := make([]obligation.Obligation, 0, len(s.policy.obligations))
	for _, ob := range s.policy.obligations {
		if ob.Name() != name {
			filtered = append(filtered, ob)
		}
	}
	s.policy.obligations = filtered
	s.txCmdTracker.TrackOp(*s.tx, DeleteObligationTxCmd{obligationToDelete: *old})
	return nil
}
