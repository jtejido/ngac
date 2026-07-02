package query_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

func requireEqualAccessRightSets(t *testing.T, expected, actual accessright.AccessRightSet) {
	t.Helper()
	if len(expected) != len(actual) {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
	for accessRight := range expected {
		if !actual.Contains(accessRight) {
			t.Fatalf("expected %q in %v", accessRight, actual)
		}
	}
}
