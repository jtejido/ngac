package statement_test

import (
	"testing"

	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	basicstmt "github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestContinueStatementSuccess(t *testing.T) {
	input := `
foreach x in ["a", "b", "c"] {
    if x == "b" {
        continue
    }

    create PC x
}
`

	pap := newStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	requireNodeExistsByName(t, pap, "a")
	requireNodeMissingByName(t, pap, "b")
	requireNodeExistsByName(t, pap, "c")
}

func TestContinueStatementMultipleLevels(t *testing.T) {
	input := `
foreach x in ["a", "b", "c"] {
    if x == "b" {
        if x == "b" {
            continue
        }
    }

    create PC x
}
`

	pap := newStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	requireNodeExistsByName(t, pap, "a")
	requireNodeMissingByName(t, pap, "b")
	requireNodeExistsByName(t, pap, "c")
}

func TestContinueStatementToFormattedString(t *testing.T) {
	stmt := basicstmt.ContinueStatement{}

	if got := stmt.ToFormattedString(0); got != "continue" {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, "continue")
	}
	if got := stmt.ToFormattedString(1); got != "    continue" {
		t.Fatalf("ToFormattedString(1) = %q, want %q", got, "    continue")
	}
}
