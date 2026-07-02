package store

import "github.com/jtejido/ngac/pkg/core/common/exception"
import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

type MemoryOperationsStore struct {
	MemoryStore
}

func NewMemoryOperationsStore(policy *MemoryPolicy, tx *MemoryTx, txCmdTracker *TxCmdTracker) *MemoryOperationsStore {
	return &MemoryOperationsStore{MemoryStore: NewMemoryStore(policy, tx, txCmdTracker)}
}

func (s *MemoryOperationsStore) SetResourceAccessRights(resourceAccessRights accessright.AccessRightSet) error {
	old := s.policy.resourceAccessRights.Clone()
	s.policy.resourceAccessRights = resourceAccessRights.Clone()
	s.txCmdTracker.TrackOp(*s.tx, SetResourceOperationsTxCmd{oldAccessRights: old})
	return nil
}

func (s *MemoryOperationsStore) CreateOperation(op any) error {
	name, err := operationName(op)
	if err != nil {
		return err
	}
	s.policy.operations[name] = op
	s.txCmdTracker.TrackOp(*s.tx, CreateOperationTxCmd{operation: op})
	return nil
}

func (s *MemoryOperationsStore) GetResourceAccessRights() (accessright.AccessRightSet, error) {
	return s.policy.resourceAccessRights.Clone(), nil
}

func (s *MemoryOperationsStore) GetOperations() ([]any, error) {
	out := make([]any, 0, len(s.policy.operations))
	for _, op := range s.policy.operations {
		out = append(out, op)
	}
	return out, nil
}

func (s *MemoryOperationsStore) GetOperationNames() ([]string, error) {
	out := make([]string, 0, len(s.policy.operations))
	for name := range s.policy.operations {
		out = append(out, name)
	}
	return out, nil
}

func (s *MemoryOperationsStore) GetOperation(name string) (any, error) {
	op, ok := s.policy.operations[name]
	if !ok {
		return nil, exception.NewOperationDoesNotExistException(name)
	}
	return op, nil
}

func (s *MemoryOperationsStore) DeleteOperation(name string) error {
	remove, ok := s.policy.operations[name]
	if !ok {
		return nil
	}
	delete(s.policy.operations, name)
	s.txCmdTracker.TrackOp(*s.tx, DeleteOperationTxCmd{operation: remove})
	return nil
}

func (s *MemoryOperationsStore) OperationExists(name string) (bool, error) {
	_, ok := s.policy.operations[name]
	return ok, nil
}
