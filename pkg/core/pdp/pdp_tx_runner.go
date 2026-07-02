package pdp

type PDPTxRunner[T any] interface {
	Run(policy *PDPTx) (T, error)
}
