package store

type TxCmdTracker struct {
	operations []TxCmd
}

func NewTxCmdTracker() *TxCmdTracker {
	return &TxCmdTracker{operations: []TxCmd{}}
}

func (t *TxCmdTracker) Operations() []TxCmd {
	out := append([]TxCmd{}, t.operations...)
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func (t *TxCmdTracker) TrackOp(tx MemoryTx, op TxCmd) {
	if !tx.Active() {
		return
	}
	t.operations = append(t.operations, op)
}

func (t *TxCmdTracker) ClearOps() {
	t.operations = []TxCmd{}
}
