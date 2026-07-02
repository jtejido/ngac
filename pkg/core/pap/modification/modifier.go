package modification

import "github.com/jtejido/ngac/pkg/core/pap/store"

type Modifier struct {
	policyStore store.PolicyStore
}

func NewModifier(policyStore store.PolicyStore) Modifier {
	return Modifier{policyStore: policyStore}
}

func (m Modifier) PolicyStore() store.PolicyStore {
	return m.policyStore
}

func (m *Modifier) SetPolicyStore(policyStore store.PolicyStore) {
	m.policyStore = policyStore
}

func (m Modifier) BeginTx() error {
	return m.policyStore.BeginTx()
}

func (m Modifier) Commit() error {
	return m.policyStore.Commit()
}

func (m Modifier) Rollback() error {
	return m.policyStore.Rollback()
}

func (m Modifier) RunTx(runner func() error) error {
	if err := m.BeginTx(); err != nil {
		return err
	}
	if err := runner(); err != nil {
		_ = m.Rollback()
		return err
	}
	return m.Commit()
}

func RunTxWithResult[T any](m Modifier, runner func() (T, error)) (T, error) {
	if err := m.BeginTx(); err != nil {
		var zero T
		return zero, err
	}
	result, err := runner()
	if err != nil {
		_ = m.Rollback()
		var zero T
		return zero, err
	}
	if err := m.Commit(); err != nil {
		var zero T
		return zero, err
	}
	return result, nil
}

type Runner[T any] func() (T, error)

type VoidRunner func() error
