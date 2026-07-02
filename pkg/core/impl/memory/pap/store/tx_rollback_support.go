package store

type TxRollbackSupport interface {
	Rollback(memoryPolicyStore *MemoryPolicyStore) error
}
