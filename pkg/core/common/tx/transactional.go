package tx

type Transactional interface {
	BeginTx() error
	Commit() error
	Rollback() error
}
