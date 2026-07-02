package store

type MemoryStore struct {
	policy       *MemoryPolicy
	tx           *MemoryTx
	txCmdTracker *TxCmdTracker
}

func NewMemoryStore(policy *MemoryPolicy, tx *MemoryTx, txCmdTracker *TxCmdTracker) MemoryStore {
	return MemoryStore{policy: policy, tx: tx, txCmdTracker: txCmdTracker}
}

func (s MemoryStore) BeginTx() error  { return s.tx.BeginTx() }
func (s MemoryStore) Commit() error   { return s.tx.Commit() }
func (s MemoryStore) Rollback() error { return s.tx.Rollback() }
