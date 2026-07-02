package operation

import "testing"

func TestSetNodePropertiesStatement(t *testing.T) {
	stmt := NewSetNodePropertiesStatement(stringLiteral("ua1"), stringMapLiteral("a", "b", "c", "d"))

	pap := newOperationTestPAP(t)
	if _, err := pap.Modify().Graph().CreatePolicyClass("pc1"); err != nil {
		t.Fatalf("CreatePolicyClass(pc1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
		t.Fatalf("CreateUserAttribute(ua1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u1", []int64{mustNodeID(t, pap, "ua1")}); err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}

	if _, err := stmt.Execute(newExecutionContext(t, pap, "u1"), pap.PAP); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	node, err := pap.Query().Graph().GetNodeByName("ua1")
	if err != nil {
		t.Fatalf("GetNodeByName(ua1) error = %v", err)
	}
	if got := node.GetProperties()["a"]; got != "b" {
		t.Fatalf("properties[a] = %q, want %q", got, "b")
	}
	if got := node.GetProperties()["c"]; got != "d" {
		t.Fatalf("properties[c] = %q, want %q", got, "d")
	}
	if got := stmt.ToFormattedString(0); got != `set properties of "ua1" to {"a": "b", "c": "d"}` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `set properties of "ua1" to {"a": "b", "c": "d"}`)
	}
	if got := stmt.ToFormattedString(1); got != `    set properties of "ua1" to {"a": "b", "c": "d"}` {
		t.Fatalf("ToFormattedString(1) = %q, want %q", got, `    set properties of "ua1" to {"a": "b", "c": "d"}`)
	}
}
