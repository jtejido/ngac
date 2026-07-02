//go:build integration

package pap_test

import (
	"os"
	"testing"

	postgrespap "github.com/jtejido/ngac/pkg/core/impl/postgres/pap"
	"github.com/jtejido/ngac/pkg/core/impl/testsuite"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestPostgresPAPIntegration(t *testing.T) {
	testsuite.RunPAPIntegration(t, newPostgresPAP)
}

func TestPostgresPAPBehavior(t *testing.T) {
	testsuite.RunPAPBehaviorTests(t, newPostgresPAP)
}

func TestPostgresOperationsModifierBehavior(t *testing.T) {
	testsuite.RunOperationsModifierBehaviorTests(t, newPostgresPAP)
}

func TestPostgresObligationsModifierBehavior(t *testing.T) {
	testsuite.RunObligationsModifierBehaviorTests(t, newPostgresPAP)
}

func TestPostgresProhibitionsModifierBehavior(t *testing.T) {
	testsuite.RunProhibitionsModifierBehaviorTests(t, newPostgresPAP)
}

func TestPostgresGraphQuerierBehavior(t *testing.T) {
	testsuite.RunGraphQuerierBehaviorTests(t, newPostgresPAP)
}

func TestPostgresGraphModifierBehavior(t *testing.T) {
	testsuite.RunGraphModifierBehaviorTests(t, newPostgresPAP)
}

func TestPostgresOperationsQuerierBehavior(t *testing.T) {
	testsuite.RunOperationsQuerierBehaviorTests(t, newPostgresPAP)
}

func TestPostgresRoutinesQuerierBehavior(t *testing.T) {
	testsuite.RunRoutinesQuerierBehaviorTests(t, newPostgresPAP)
}

func TestPostgresObligationsQuerierBehavior(t *testing.T) {
	testsuite.RunObligationsQuerierBehaviorTests(t, newPostgresPAP)
}

func TestPostgresProhibitionsQuerierBehavior(t *testing.T) {
	testsuite.RunProhibitionsQuerierBehaviorTests(t, newPostgresPAP)
}

func TestPostgresAccessQuerierBehavior(t *testing.T) {
	testsuite.RunAccessQuerierBehaviorTests(t, newPostgresPAP)
}

func newPostgresPAP(t *testing.T) *corepap.PAP {
	dsn := os.Getenv("NGAC_POSTGRES_TEST_DSN")
	if dsn == "" {
		dsn = "host=127.0.0.1 user=ngac password=ngac dbname=ngac_test port=5432 sslmode=disable"
	}

	pap, err := postgrespap.NewPostgresPAP(dsn, postgrespap.Options{})
	if err != nil {
		t.Fatalf("NewPostgresPAP() error = %v", err)
	}
	t.Cleanup(func() {
		if err := pap.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})
	pap.WithIDGenerator(util.TestIDGenerator{})
	if err := pap.Reset(); err != nil {
		t.Fatalf("Reset() error = %v", err)
	}
	return pap.CorePAP()
}
