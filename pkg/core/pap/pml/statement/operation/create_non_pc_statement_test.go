package operation

import (
	"testing"

	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
)

func TestCreateNonPCStatement(t *testing.T) {
	stmt1 := NewCreateNonPCStatement(stringLiteral("ua1"), commonnode.UA, stringArrayLiteral("pc1"))
	stmt2 := NewCreateNonPCStatement(stringLiteral("oa1"), commonnode.OA, stringArrayLiteral("pc1"))
	stmt3 := NewCreateNonPCStatement(stringLiteral("u1"), commonnode.U, stringArrayLiteral("ua1"))
	stmt4 := NewCreateNonPCStatement(stringLiteral("o1"), commonnode.O, stringArrayLiteral("oa1"))

	pap := newOperationTestPAP(t)
	if _, err := pap.Modify().Graph().CreatePolicyClass("pc1"); err != nil {
		t.Fatalf("CreatePolicyClass(pc1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
		t.Fatalf("CreateUserAttribute(ua2) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u2", []int64{mustNodeID(t, pap, "ua2")}); err != nil {
		t.Fatalf("CreateUser(u2) error = %v", err)
	}

	execCtx := newExecutionContext(t, pap, "u2")
	for _, stmt := range []CreateNonPCStatement{stmt1, stmt2, stmt3, stmt4} {
		if _, err := stmt.Execute(execCtx, pap.PAP); err != nil {
			t.Fatalf("Execute(%q) error = %v", stmt.ToFormattedString(0), err)
		}
	}

	requireNodeExists(t, pap, "ua1", true)
	requireNodeExists(t, pap, "oa1", true)
	requireNodeExists(t, pap, "u1", true)
	requireNodeExists(t, pap, "o1", true)
	requireAdjacentDescendantsContain(t, pap, "ua1", "pc1")
	requireAdjacentDescendantsContain(t, pap, "oa1", "pc1")
	requireAdjacentDescendantsContain(t, pap, "u1", "ua1")
	requireAdjacentDescendantsContain(t, pap, "o1", "oa1")

	if got := stmt1.ToFormattedString(0); got != `create UA "ua1" in ["pc1"]` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `create UA "ua1" in ["pc1"]`)
	}
	if got := stmt1.ToFormattedString(1); got != `    create UA "ua1" in ["pc1"]` {
		t.Fatalf("ToFormattedString(1) = %q, want %q", got, `    create UA "ua1" in ["pc1"]`)
	}
}
