package store

import (
	"github.com/jtejido/ngac/pkg/core/common/prohibition"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

const (
	subjectKindNode    = "node"
	subjectKindProcess = "process"
)

type GormProhibitionsStore struct {
	baseGormStore
}

func (s *GormProhibitionsStore) CreateNodeProhibition(name string, nodeID int64, arset accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error {
	record, err := newProhibitionRecord(name, subjectKindNode, nodeID, "", arset, inclusionSet, exclusionSet, isConjunctive)
	if err != nil {
		return err
	}
	return s.policyStore.repositories.Prohibitions().Create(s.db(), record)
}

func (s *GormProhibitionsStore) CreateProcessProhibition(name string, userID int64, process string, arset accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error {
	record, err := newProhibitionRecord(name, subjectKindProcess, userID, process, arset, inclusionSet, exclusionSet, isConjunctive)
	if err != nil {
		return err
	}
	return s.policyStore.repositories.Prohibitions().Create(s.db(), record)
}

func (s *GormProhibitionsStore) DeleteProhibition(name string) error {
	return s.policyStore.repositories.Prohibitions().Delete(s.db(), name)
}

func (s *GormProhibitionsStore) GetAllProhibitions() ([]prohibition.Prohibition, error) {
	records, err := s.policyStore.repositories.Prohibitions().List(s.db())
	if err != nil {
		return nil, err
	}
	return decodeProhibitions(records)
}

func (s *GormProhibitionsStore) GetNodeProhibitions(nodeID int64) ([]prohibition.Prohibition, error) {
	records, err := s.policyStore.repositories.Prohibitions().ListBySubject(s.db(), subjectKindNode, nodeID)
	if err != nil {
		return nil, err
	}
	return decodeProhibitions(records)
}

func (s *GormProhibitionsStore) GetProcessProhibitions(process string) ([]prohibition.Prohibition, error) {
	records, err := s.policyStore.repositories.Prohibitions().ListByProcess(s.db(), process)
	if err != nil {
		return nil, err
	}
	return decodeProhibitions(records)
}

func (s *GormProhibitionsStore) GetProhibition(name string) (*prohibition.Prohibition, error) {
	record, err := s.policyStore.repositories.Prohibitions().FindByName(s.db(), name)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, nil
	}
	decoded, err := buildProhibition(record)
	if err != nil {
		return nil, err
	}
	return decoded, nil
}

func (s *GormProhibitionsStore) ProhibitionExists(name string) (bool, error) {
	record, err := s.policyStore.repositories.Prohibitions().FindByName(s.db(), name)
	return record != nil, err
}

func newProhibitionRecord(name, subjectKind string, subjectNodeID int64, process string, arset accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) (ProhibitionRecord, error) {
	encodedARSet, err := marshalAccessRightSet(arset)
	if err != nil {
		return ProhibitionRecord{}, err
	}
	encodedInclusions, err := marshalIDSet(inclusionSet)
	if err != nil {
		return ProhibitionRecord{}, err
	}
	encodedExclusions, err := marshalIDSet(exclusionSet)
	if err != nil {
		return ProhibitionRecord{}, err
	}
	return ProhibitionRecord{
		Name:             name,
		SubjectKind:      subjectKind,
		SubjectNodeID:    subjectNodeID,
		Process:          process,
		AccessRightsJSON: encodedARSet,
		InclusionJSON:    encodedInclusions,
		ExclusionJSON:    encodedExclusions,
		IsConjunctive:    isConjunctive,
	}, nil
}

func decodeProhibitions(records []ProhibitionRecord) ([]prohibition.Prohibition, error) {
	out := make([]prohibition.Prohibition, 0, len(records))
	for _, record := range records {
		decoded, err := buildProhibition(&record)
		if err != nil {
			return nil, err
		}
		out = append(out, *decoded)
	}
	return out, nil
}
