package store

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	obresp "github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type GormObligationsStore struct {
	baseGormStore
}

func (s *GormObligationsStore) CreateObligation(author policyctx.NodeUserContext, name string, eventPattern obevent.EventPattern, obligationResponse obresp.ObligationResponse) error {
	authorID, err := s.resolveAuthorID(author)
	if err != nil {
		return err
	}
	item := obligation.NewObligation(author, name, eventPattern, obligationResponse)
	data, err := s.policyStore.obligationCodec.Encode(item)
	if err != nil {
		return err
	}
	return s.policyStore.repositories.Obligations().Create(s.db(), ObligationRecord{
		Name:           name,
		AuthorNodeID:   authorID,
		ArtifactFormat: s.policyStore.obligationCodec.Format(),
		Data:           data,
	})
}

func (s *GormObligationsStore) DeleteObligation(name string) error {
	return s.policyStore.repositories.Obligations().Delete(s.db(), name)
}

func (s *GormObligationsStore) GetObligations() ([]obligation.Obligation, error) {
	records, err := s.policyStore.repositories.Obligations().List(s.db())
	if err != nil {
		return nil, err
	}
	return s.decodeObligations(records)
}

func (s *GormObligationsStore) ObligationExists(name string) (bool, error) {
	record, err := s.policyStore.repositories.Obligations().FindByName(s.db(), name)
	return record != nil, err
}

func (s *GormObligationsStore) GetObligation(name string) (*obligation.Obligation, error) {
	record, err := s.policyStore.repositories.Obligations().FindByName(s.db(), name)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, nil
	}
	decoded, err := s.decodeObligation(*record)
	if err != nil {
		return nil, err
	}
	return &decoded, nil
}

func (s *GormObligationsStore) GetObligationsWithAuthor(authorCtx policyctx.NodeUserContext) ([]obligation.Obligation, error) {
	authorID, err := s.resolveAuthorID(authorCtx)
	if err != nil {
		return nil, err
	}
	records, err := s.policyStore.repositories.Obligations().ListByAuthor(s.db(), authorID)
	if err != nil {
		return nil, err
	}
	return s.decodeObligations(records)
}

func (s *GormObligationsStore) resolveAuthorID(author policyctx.NodeUserContext) (int64, error) {
	ids, err := author.ResolveNodeIDs(s.policyStore.graph)
	if err != nil {
		return 0, err
	}
	if len(ids) != 1 {
		return 0, exception.NewPMException("obligation author must resolve to exactly one node")
	}
	return ids[0], nil
}

func (s *GormObligationsStore) decodeObligations(records []ObligationRecord) ([]obligation.Obligation, error) {
	out := make([]obligation.Obligation, 0, len(records))
	for _, record := range records {
		decoded, err := s.decodeObligation(record)
		if err != nil {
			return nil, err
		}
		out = append(out, decoded)
	}
	return out, nil
}

func (s *GormObligationsStore) decodeObligation(record ObligationRecord) (obligation.Obligation, error) {
	if err := requireCodecFormat(record.ArtifactFormat, s.policyStore.obligationCodec.Format()); err != nil {
		return obligation.Obligation{}, err
	}
	return s.policyStore.obligationCodec.Decode(record.Data)
}
