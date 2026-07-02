package operation

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

func TestAssociateStatement(t *testing.T) {
	stmt := NewAssociateStatement(stringLiteral("ua1"), stringLiteral("oa1"), stringArrayLiteral("read"))

	pap := newOperationTestPAP(t)
	if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")); err != nil {
		t.Fatalf("SetResourceAccessRights() error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreatePolicyClass("pc1"); err != nil {
		t.Fatalf("CreatePolicyClass(pc1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
		t.Fatalf("CreateUserAttribute(ua1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u1", []int64{mustNodeID(t, pap, "ua1")}); err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
		t.Fatalf("CreateObjectAttribute(oa1) error = %v", err)
	}

	if _, err := stmt.Execute(newExecutionContext(t, pap, "u1"), pap.PAP); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	requireAssociation(t, pap, "ua1", "oa1", "read")
	if got := stmt.ToFormattedString(0); got != `associate "ua1" to "oa1" with ["read"]` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `associate "ua1" to "oa1" with ["read"]`)
	}
	if got := stmt.ToFormattedString(1); got != `    associate "ua1" to "oa1" with ["read"]` {
		t.Fatalf("ToFormattedString(1) = %q, want %q", got, `    associate "ua1" to "oa1" with ["read"]`)
	}
}
