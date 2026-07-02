package operation

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

func TestDissociateStatement(t *testing.T) {
	stmt := NewDissociateStatement(stringLiteral("ua1"), stringLiteral("oa1"))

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
	if err := pap.Modify().Graph().Associate(mustNodeID(t, pap, "ua1"), mustNodeID(t, pap, "oa1"), accessright.New("read")); err != nil {
		t.Fatalf("Associate() error = %v", err)
	}

	if _, err := stmt.Execute(newExecutionContext(t, pap, "u1"), pap.PAP); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	requireNoAssociation(t, pap, "ua1", "oa1")
	if got := stmt.ToFormattedString(0); got != `dissociate "ua1" from "oa1"` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `dissociate "ua1" from "oa1"`)
	}
	if got := stmt.ToFormattedString(1); got != `    dissociate "ua1" from "oa1"` {
		t.Fatalf("ToFormattedString(1) = %q, want %q", got, `    dissociate "ua1" from "oa1"`)
	}
}
