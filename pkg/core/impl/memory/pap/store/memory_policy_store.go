package store

import "github.com/jtejido/ngac/pkg/core/common/exception"
import corestore "github.com/jtejido/ngac/pkg/core/pap/store"

type MemoryPolicyStore struct {
	txCmdTracker *TxCmdTracker
	tx           *MemoryTx
	policy       *MemoryPolicy

	graph        *MemoryGraphStore
	prohibitions *MemoryProhibitionsStore
	obligations  *MemoryObligationsStore
	operations   *MemoryOperationsStore
}

func NewMemoryPolicyStore() *MemoryPolicyStore {
	policy := NewMemoryPolicy()
	tx := &MemoryTx{}
	txCmdTracker := NewTxCmdTracker()
	return &MemoryPolicyStore{
		txCmdTracker: txCmdTracker,
		tx:           tx,
		policy:       policy,
		graph:        NewMemoryGraphStore(policy, tx, txCmdTracker),
		prohibitions: NewMemoryProhibitionsStore(policy, tx, txCmdTracker),
		obligations:  NewMemoryObligationsStore(policy, tx, txCmdTracker),
		operations:   NewMemoryOperationsStore(policy, tx, txCmdTracker),
	}
}

func (s *MemoryPolicyStore) Graph() corestore.GraphStore               { return s.graph }
func (s *MemoryPolicyStore) Prohibitions() corestore.ProhibitionsStore { return s.prohibitions }
func (s *MemoryPolicyStore) Obligations() corestore.ObligationsStore   { return s.obligations }
func (s *MemoryPolicyStore) Operations() corestore.OperationsStore     { return s.operations }
func (s *MemoryPolicyStore) Reset() error                              { s.policy.Reset(); return nil }
func (s *MemoryPolicyStore) BeginTx() error                            { return s.tx.BeginTx() }
func (s *MemoryPolicyStore) Commit() error {
	if err := s.tx.Commit(); err != nil {
		return err
	}
	if s.tx.Counter() == 0 {
		s.txCmdTracker.ClearOps()
	}
	return nil
}

func (s *MemoryPolicyStore) Rollback() error {
	if err := s.tx.Rollback(); err != nil {
		return err
	}
	for _, txCmd := range s.txCmdTracker.Operations() {
		if err := txCmd.Rollback(s); err != nil {
			return exception.WrapPMExceptionWithMessage("error during tx rollback", err)
		}
	}
	s.txCmdTracker.ClearOps()
	return nil
}

func operationName(op any) (string, error) {
	if named, ok := op.(interface{ GetName() string }); ok {
		return named.GetName(), nil
	}
	return "", exception.NewPMException("operation has no name")
}
