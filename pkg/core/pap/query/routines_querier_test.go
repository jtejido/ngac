package query_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/impl/testsuite"
)

func TestRoutinesQuerier(t *testing.T) {
	testsuite.RunRoutinesQuerierBehaviorTests(t, newOperationsQueryTestPAP)
}
