//go:build integration

package pap_test

import (
	"os"
	"testing"

	mysqlpap "github.com/jtejido/ngac/pkg/core/impl/mysql/pap"
	"github.com/jtejido/ngac/pkg/core/impl/testsuite"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestMySQLPAPIntegration(t *testing.T) {
	testsuite.RunPAPIntegration(t, newMySQLPAP)
}

func TestMySQLPAPBehavior(t *testing.T) {
	testsuite.RunPAPBehaviorTests(t, newMySQLPAP)
}

func TestMySQLOperationsModifierBehavior(t *testing.T) {
	testsuite.RunOperationsModifierBehaviorTests(t, newMySQLPAP)
}

func TestMySQLObligationsModifierBehavior(t *testing.T) {
	testsuite.RunObligationsModifierBehaviorTests(t, newMySQLPAP)
}

func TestMySQLProhibitionsModifierBehavior(t *testing.T) {
	testsuite.RunProhibitionsModifierBehaviorTests(t, newMySQLPAP)
}

func TestMySQLGraphQuerierBehavior(t *testing.T) {
	testsuite.RunGraphQuerierBehaviorTests(t, newMySQLPAP)
}

func TestMySQLGraphModifierBehavior(t *testing.T) {
	testsuite.RunGraphModifierBehaviorTests(t, newMySQLPAP)
}

func TestMySQLOperationsQuerierBehavior(t *testing.T) {
	testsuite.RunOperationsQuerierBehaviorTests(t, newMySQLPAP)
}

func TestMySQLRoutinesQuerierBehavior(t *testing.T) {
	testsuite.RunRoutinesQuerierBehaviorTests(t, newMySQLPAP)
}

func TestMySQLObligationsQuerierBehavior(t *testing.T) {
	testsuite.RunObligationsQuerierBehaviorTests(t, newMySQLPAP)
}

func TestMySQLProhibitionsQuerierBehavior(t *testing.T) {
	testsuite.RunProhibitionsQuerierBehaviorTests(t, newMySQLPAP)
}

func TestMySQLAccessQuerierBehavior(t *testing.T) {
	testsuite.RunAccessQuerierBehaviorTests(t, newMySQLPAP)
}

func newMySQLPAP(t *testing.T) *corepap.PAP {
	dsn := os.Getenv("NGAC_MYSQL_TEST_DSN")
	if dsn == "" {
		dsn = "ngac:ngac@tcp(127.0.0.1:3306)/ngac_test?charset=utf8mb4&parseTime=True&loc=Local"
	}

	pap, err := mysqlpap.NewMySQLPAP(dsn, mysqlpap.Options{})
	if err != nil {
		t.Fatalf("NewMySQLPAP() error = %v", err)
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
