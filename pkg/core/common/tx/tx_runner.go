package tx

func RunTx[T Transactional, V any](transactor T, runner func() (V, error)) (V, error) {
	if err := transactor.BeginTx(); err != nil {
		var zero V
		return zero, err
	}

	result, err := runner()
	if err != nil {
		_ = transactor.Rollback()
		var zero V
		return zero, err
	}

	if err := transactor.Commit(); err != nil {
		var zero V
		return zero, err
	}

	return result, nil
}
