package pap_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/impl/testsuite"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestPAP(t *testing.T) {
	testsuite.RunPAPBehaviorTests(t, newTestPAP)
}

func newTestPAP(t *testing.T) *corepap.PAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap.CorePAP()
}
