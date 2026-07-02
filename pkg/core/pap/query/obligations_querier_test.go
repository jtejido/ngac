package query_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/impl/testsuite"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestObligationsQuerier(t *testing.T) {
	testsuite.RunObligationsQuerierBehaviorTests(t, newObligationsQueryTestPAP)
}

func newObligationsQueryTestPAP(t *testing.T) *corepap.PAP {
	t.Helper()
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	pap.WithIDGenerator(util.TestIDGenerator{})
	return pap.CorePAP()
}
