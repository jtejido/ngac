package store

import (
	"github.com/jtejido/ngac/pkg/core/common/artifact"
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	corestore "github.com/jtejido/ngac/pkg/core/pap/store"
	neo4j "github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

type Options struct {
	DatabaseName    string
	OperationCodec  artifact.Codec[any]
	ObligationCodec artifact.Codec[obligation.Obligation]
}

type Neo4jEmbeddedPolicyStore struct {
	driver          neo4j.Driver
	txHandler       *TxHandler
	operationCodec  artifact.Codec[any]
	obligationCodec artifact.Codec[obligation.Obligation]

	graph        *Neo4jEmbeddedGraphStore
	prohibitions *Neo4jEmbeddedProhibitionsStore
	obligations  *Neo4jEmbeddedObligationsStore
	operations   *Neo4jEmbeddedOperationsStore
}

var _ corestore.PolicyStore = (*Neo4jEmbeddedPolicyStore)(nil)

func NewNeo4jEmbeddedPolicyStore(uri string, auth neo4j.AuthToken, options Options) (*Neo4jEmbeddedPolicyStore, error) {
	driver, err := neo4j.NewDriver(uri, auth)
	if err != nil {
		return nil, exception.WrapPMException(err)
	}
	return NewNeo4jEmbeddedPolicyStoreWithDriver(driver, options)
}

func NewNeo4jEmbeddedPolicyStoreWithDriver(driver neo4j.Driver, options Options) (*Neo4jEmbeddedPolicyStore, error) {
	if driver == nil {
		return nil, exception.NewPMException("neo4j driver is nil")
	}

	operationCodec := options.OperationCodec
	if operationCodec == nil {
		operationCodec = artifact.NewRuntimeRegistryCodec[any]("operation", "op")
	}
	obligationCodec := options.ObligationCodec
	if obligationCodec == nil {
		obligationCodec = artifact.NewRuntimeRegistryCodec[obligation.Obligation]("obligation", "obl")
	}

	txHandler := NewTxHandler(driver, neo4j.SessionConfig{DatabaseName: options.DatabaseName})
	store := &Neo4jEmbeddedPolicyStore{
		driver:          driver,
		txHandler:       txHandler,
		operationCodec:  operationCodec,
		obligationCodec: obligationCodec,
	}
	store.graph = &Neo4jEmbeddedGraphStore{txHandler: txHandler}
	store.prohibitions = &Neo4jEmbeddedProhibitionsStore{txHandler: txHandler}
	store.obligations = &Neo4jEmbeddedObligationsStore{
		txHandler:       txHandler,
		graph:           store.graph,
		obligationCodec: obligationCodec,
	}
	store.operations = &Neo4jEmbeddedOperationsStore{
		txHandler:      txHandler,
		operationCodec: operationCodec,
	}
	return store, nil
}

func (s *Neo4jEmbeddedPolicyStore) Graph() corestore.GraphStore               { return s.graph }
func (s *Neo4jEmbeddedPolicyStore) Prohibitions() corestore.ProhibitionsStore { return s.prohibitions }
func (s *Neo4jEmbeddedPolicyStore) Obligations() corestore.ObligationsStore   { return s.obligations }
func (s *Neo4jEmbeddedPolicyStore) Operations() corestore.OperationsStore     { return s.operations }
func (s *Neo4jEmbeddedPolicyStore) BeginTx() error                            { return s.txHandler.BeginTx() }
func (s *Neo4jEmbeddedPolicyStore) Commit() error                             { return s.txHandler.Commit() }
func (s *Neo4jEmbeddedPolicyStore) Rollback() error                           { return s.txHandler.Rollback() }

func (s *Neo4jEmbeddedPolicyStore) Reset() error {
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run("MATCH (n) DETACH DELETE n", nil)
		return wrapNeo4jError(err)
	})
}
