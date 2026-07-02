package store

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

const resourceAccessRightsRecordName = "resource_access_rights"

type GormOperationsStore struct {
	baseGormStore
}

func (s *GormOperationsStore) SetResourceAccessRights(resourceAccessRights accessright.AccessRightSet) error {
	encoded, err := marshalAccessRightSet(resourceAccessRights)
	if err != nil {
		return err
	}
	return s.policyStore.repositories.Operations().UpsertResourceAccessRights(s.db(), ResourceAccessRightsRecord{
		Name:             resourceAccessRightsRecordName,
		AccessRightsJSON: encoded,
	})
}

func (s *GormOperationsStore) CreateOperation(op any) error {
	data, err := s.policyStore.operationCodec.Encode(op)
	if err != nil {
		return err
	}
	name, err := operationName(op)
	if err != nil {
		return err
	}
	return s.policyStore.repositories.Operations().Create(s.db(), OperationRecord{
		Name:           name,
		ArtifactFormat: s.policyStore.operationCodec.Format(),
		Data:           data,
	})
}

func (s *GormOperationsStore) DeleteOperation(name string) error {
	return s.policyStore.repositories.Operations().Delete(s.db(), name)
}

func (s *GormOperationsStore) GetResourceAccessRights() (accessright.AccessRightSet, error) {
	record, err := s.policyStore.repositories.Operations().GetResourceAccessRights(s.db(), resourceAccessRightsRecordName)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return accessright.New(), nil
	}
	return unmarshalAccessRightSet(record.AccessRightsJSON)
}

func (s *GormOperationsStore) GetOperations() ([]any, error) {
	records, err := s.policyStore.repositories.Operations().List(s.db())
	if err != nil {
		return nil, err
	}
	out := make([]any, 0, len(records))
	for _, record := range records {
		if err := requireCodecFormat(record.ArtifactFormat, s.policyStore.operationCodec.Format()); err != nil {
			return nil, err
		}
		decoded, err := s.policyStore.operationCodec.Decode(record.Data)
		if err != nil {
			return nil, err
		}
		out = append(out, decoded)
	}
	return out, nil
}

func (s *GormOperationsStore) GetOperationNames() ([]string, error) {
	records, err := s.policyStore.repositories.Operations().List(s.db())
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(records))
	for _, record := range records {
		out = append(out, record.Name)
	}
	return out, nil
}

func (s *GormOperationsStore) GetOperation(name string) (any, error) {
	record, err := s.policyStore.repositories.Operations().FindByName(s.db(), name)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, nil
	}
	if err := requireCodecFormat(record.ArtifactFormat, s.policyStore.operationCodec.Format()); err != nil {
		return nil, err
	}
	return s.policyStore.operationCodec.Decode(record.Data)
}

func (s *GormOperationsStore) OperationExists(name string) (bool, error) {
	record, err := s.policyStore.repositories.Operations().FindByName(s.db(), name)
	return record != nil, err
}
