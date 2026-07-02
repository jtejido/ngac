package operation

import "testing"

func TestAssignStatement(t *testing.T) {
	stmt := NewAssignStatement(stringLiteral("u1"), stringArrayLiteral("ua2", "ua3"))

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
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua3", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
		t.Fatalf("CreateUserAttribute(ua3) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u1", []int64{mustNodeID(t, pap, "ua1")}); err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}

	if _, err := stmt.Execute(newExecutionContext(t, pap, "u1"), pap.PAP); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	requireAdjacentDescendantsContain(t, pap, "u1", "ua1", "ua2", "ua3")
	if got := stmt.ToFormattedString(0); got != `assign "u1" to ["ua2", "ua3"]` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `assign "u1" to ["ua2", "ua3"]`)
	}
	if got := stmt.ToFormattedString(1); got != `    assign "u1" to ["ua2", "ua3"]` {
		t.Fatalf("ToFormattedString(1) = %q, want %q", got, `    assign "u1" to ["ua2", "ua3"]`)
	}
}
