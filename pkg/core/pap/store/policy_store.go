package store

import "github.com/jtejido/ngac/pkg/core/common/tx"

type PolicyStore interface {
	tx.Transactional

	Graph() GraphStore
	Prohibitions() ProhibitionsStore
	Obligations() ObligationsStore
	Operations() OperationsStore

	Reset() error
}
