package store

type MemoryTx struct {
	active  bool
	counter int
}

func NewMemoryTx() MemoryTx {
	return MemoryTx{}
}

func NewMemoryTxWithState(active bool, counter int) MemoryTx {
	return MemoryTx{active: active, counter: counter}
}

func (tx MemoryTx) Active() bool {
	return tx.active
}

func (tx *MemoryTx) SetActive(active bool) {
	tx.active = active
}

func (tx MemoryTx) Counter() int {
	return tx.counter
}

func (tx *MemoryTx) SetCounter(counter int) {
	tx.counter = counter
}

func (tx *MemoryTx) BeginTx() error {
	tx.active = true
	tx.counter++
	return nil
}

func (tx *MemoryTx) Commit() error {
	tx.counter--
	tx.active = tx.counter != 0
	return nil
}

func (tx *MemoryTx) Rollback() error {
	tx.counter = 0
	tx.active = false
	return nil
}
