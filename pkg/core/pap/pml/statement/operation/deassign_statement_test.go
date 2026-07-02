package operation

import "testing"

func TestDeassignStatement(t *testing.T) {
	stmt := NewDeassignStatement(stringLiteral("ua3"), stringArrayLiteral("ua1", "ua2"))

	pap := newOperationTestPAP(t)
	if _, err := pap.Modify().Graph().CreatePolicyClass("pc1"); err != nil {
		t.Fatalf("CreatePolicyClass(pc1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
		t.Fatalf("CreateUserAttribute(ua1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
		t.Fatalf("CreateUserAttribute(ua2) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua3", []int64{mustNodeID(t, pap, "ua1"), mustNodeID(t, pap, "ua2"), mustNodeID(t, pap, "pc1")}); err != nil {
		t.Fatalf("CreateUserAttribute(ua3) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u1", []int64{mustNodeID(t, pap, "ua1")}); err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}

	if _, err := stmt.Execute(newExecutionContext(t, pap, "u1"), pap.PAP); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	requireAdjacentDescendantsContain(t, pap, "ua3", "pc1")
	if got := stmt.ToFormattedString(0); got != `deassign "ua3" from ["ua1", "ua2"]` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `deassign "ua3" from ["ua1", "ua2"]`)
	}
	if got := stmt.ToFormattedString(1); got != `    deassign "ua3" from ["ua1", "ua2"]` {
		t.Fatalf("ToFormattedString(1) = %q, want %q", got, `    deassign "ua3" from ["ua1", "ua2"]`)
	}
}
