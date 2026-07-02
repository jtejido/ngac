package store

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
	neo4j "github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

type Neo4jTxRunner interface {
	RunTx(tx neo4j.Transaction) error
}

type TxHandler struct {
	driver        neo4j.Driver
	sessionConfig neo4j.SessionConfig
	session       neo4j.Session
	tx            neo4j.Transaction
	txDepth       int
}

func NewTxHandler(driver neo4j.Driver, sessionConfig neo4j.SessionConfig) *TxHandler {
	return &TxHandler{driver: driver, sessionConfig: sessionConfig}
}

func (h *TxHandler) BeginTx() error {
	if h.tx == nil {
		h.session = h.driver.NewSession(h.sessionConfig)
		tx, err := h.session.BeginTransaction()
		if err != nil {
			_ = h.session.Close()
			h.session = nil
			return exception.WrapPMException(err)
		}
		h.tx = tx
	}
	h.txDepth++
	return nil
}

func (h *TxHandler) Commit() error {
	if h.tx == nil {
		return nil
	}
	if h.txDepth > 1 {
		h.txDepth--
		return nil
	}
	err := h.tx.Commit()
	closeErr := h.close()
	if err != nil {
		return exception.WrapPMException(err)
	}
	return closeErr
}

func (h *TxHandler) Rollback() error {
	if h.tx == nil {
		return nil
	}
	err := h.tx.Rollback()
	closeErr := h.close()
	if err != nil {
		return exception.WrapPMException(err)
	}
	return closeErr
}

func (h *TxHandler) Run(fn func(neo4j.Transaction) error) error {
	if h.tx != nil {
		return fn(h.tx)
	}

	session := h.driver.NewSession(h.sessionConfig)
	defer session.Close()

	tx, err := session.BeginTransaction()
	if err != nil {
		return exception.WrapPMException(err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return exception.WrapPMException(err)
	}
	return nil
}

func (h *TxHandler) RunTx(runner Neo4jTxRunner) error {
	return h.Run(runner.RunTx)
}

func (h *TxHandler) close() error {
	if h.tx != nil {
		h.tx.Close()
	}
	h.tx = nil
	h.txDepth = 0
	if h.session != nil {
		if err := h.session.Close(); err != nil {
			h.session = nil
			return exception.WrapPMException(err)
		}
	}
	h.session = nil
	return nil
}
