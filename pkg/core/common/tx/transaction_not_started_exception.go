package tx

import "github.com/jtejido/ngac/pkg/core/common/exception"

type TransactionNotStartedException struct{ *exception.PMException }

func NewTransactionNotStartedException() *TransactionNotStartedException {
	return &TransactionNotStartedException{PMException: exception.NewPMException("a transaction has not been started using beginTx()")}
}
