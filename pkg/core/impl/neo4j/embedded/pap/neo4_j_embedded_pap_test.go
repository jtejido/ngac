//go:build integration

package pap_test

import (
	"os"
	"testing"

	neo4jpap "github.com/jtejido/ngac/pkg/core/impl/neo4j/embedded/pap"
	"github.com/jtejido/ngac/pkg/core/impl/testsuite"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestNeo4JEmbeddedPAPIntegration(t *testing.T) {
	testsuite.RunPAPIntegration(t, newNeo4jPAP)
}

func TestNeo4JEmbeddedPAPBehavior(t *testing.T) {
	testsuite.RunPAPBehaviorTests(t, newNeo4jPAP)
}

func TestNeo4JEmbeddedOperationsModifierBehavior(t *testing.T) {
	testsuite.RunOperationsModifierBehaviorTests(t, newNeo4jPAP)
}

func TestNeo4JEmbeddedObligationsModifierBehavior(t *testing.T) {
	testsuite.RunObligationsModifierBehaviorTests(t, newNeo4jPAP)
}

func TestNeo4JEmbeddedProhibitionsModifierBehavior(t *testing.T) {
	testsuite.RunProhibitionsModifierBehaviorTests(t, newNeo4jPAP)
}

func TestNeo4JEmbeddedGraphQuerierBehavior(t *testing.T) {
	testsuite.RunGraphQuerierBehaviorTests(t, newNeo4jPAP)
}

func TestNeo4JEmbeddedGraphModifierBehavior(t *testing.T) {
	testsuite.RunGraphModifierBehaviorTests(t, newNeo4jPAP)
}

func TestNeo4JEmbeddedOperationsQuerierBehavior(t *testing.T) {
	testsuite.RunOperationsQuerierBehaviorTests(t, newNeo4jPAP)
}

func TestNeo4JEmbeddedRoutinesQuerierBehavior(t *testing.T) {
	testsuite.RunRoutinesQuerierBehaviorTests(t, newNeo4jPAP)
}

func TestNeo4JEmbeddedObligationsQuerierBehavior(t *testing.T) {
	testsuite.RunObligationsQuerierBehaviorTests(t, newNeo4jPAP)
}

func TestNeo4JEmbeddedProhibitionsQuerierBehavior(t *testing.T) {
	testsuite.RunProhibitionsQuerierBehaviorTests(t, newNeo4jPAP)
}

func TestNeo4JEmbeddedAccessQuerierBehavior(t *testing.T) {
	testsuite.RunAccessQuerierBehaviorTests(t, newNeo4jPAP)
}

func newNeo4jPAP(t *testing.T) *corepap.PAP {
	uri := os.Getenv("NGAC_NEO4J_TEST_URI")
	if uri == "" {
		uri = "neo4j://127.0.0.1:7687"
	}
	username := os.Getenv("NGAC_NEO4J_TEST_USER")
	if username == "" {
		username = "neo4j"
	}
	password := os.Getenv("NGAC_NEO4J_TEST_PASSWORD")
	if password == "" {
		password = "ngacneo4j"
	}

	pap, err := neo4jpap.NewNeo4jEmbeddedPAP(uri, username, password, neo4jpap.Options{})
	if err != nil {
		t.Fatalf("NewNeo4jEmbeddedPAP() error = %v", err)
	}
	pap.WithIDGenerator(util.TestIDGenerator{})
	if err := pap.Reset(); err != nil {
		t.Fatalf("Reset() error = %v", err)
	}
	return pap.CorePAP()
}
