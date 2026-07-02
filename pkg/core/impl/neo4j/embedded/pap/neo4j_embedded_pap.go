package pap

import (
	"github.com/jtejido/ngac/pkg/core/impl/neo4j/embedded/pap/store"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	neo4j "github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

type Options = store.Options

type Neo4jEmbeddedPAP struct {
	*corepap.PAP
	Store *store.Neo4jEmbeddedPolicyStore
}

func NewNeo4jEmbeddedPAP(uri, username, password string, options Options) (*Neo4jEmbeddedPAP, error) {
	policyStore, err := store.NewNeo4jEmbeddedPolicyStore(uri, neo4j.BasicAuth(username, password, ""), options)
	if err != nil {
		return nil, err
	}
	return NewNeo4jEmbeddedPAPWithStore(policyStore)
}

func NewNeo4jEmbeddedPAPWithStore(policyStore *store.Neo4jEmbeddedPolicyStore) (*Neo4jEmbeddedPAP, error) {
	pap, err := corepap.NewPAPWithStore(policyStore)
	if err != nil {
		return nil, err
	}
	return &Neo4jEmbeddedPAP{PAP: pap, Store: policyStore}, nil
}
