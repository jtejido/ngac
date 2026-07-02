package operation

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

func TestSetResourceAccessRightsStatement(t *testing.T) {
	stmt := NewSetResourceAccessRightsStatement(stringArrayLiteral("a", "b", "c", "d"))

	pap := newOperationTestPAP(t)
	if _, err := stmt.Execute(newExecutionContext(t, pap, ""), pap.PAP); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	got, err := pap.Query().Operations().GetResourceAccessRights()
	if err != nil {
		t.Fatalf("GetResourceAccessRights() error = %v", err)
	}
	if !equalAccessRightSets(got, accessright.New("a", "b", "c", "d")) {
		t.Fatalf("GetResourceAccessRights() = %v, want %v", got, accessright.New("a", "b", "c", "d"))
	}
	if got := stmt.ToFormattedString(0); got != `set resource access rights ["a", "b", "c", "d"]` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `set resource access rights ["a", "b", "c", "d"]`)
	}
	if got := stmt.ToFormattedString(1); got != `    set resource access rights ["a", "b", "c", "d"]` {
		t.Fatalf("ToFormattedString(1) = %q, want %q", got, `    set resource access rights ["a", "b", "c", "d"]`)
	}
}
