package statement_test

import (
	"testing"

	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	basicstmt "github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestBreakStatementSuccess(t *testing.T) {
	input := `
foreach x in ["a", "b", "c"] {
    create PC x

    if x == "b" {
        break
    }
}
`

	pap := newStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	requireNodeExistsByName(t, pap, "a")
	requireNodeExistsByName(t, pap, "b")
	requireNodeMissingByName(t, pap, "c")
}

func TestBreakStatementMultipleLevels(t *testing.T) {
	input := `
foreach x in ["a", "b", "c"] {
    create PC x

    if x == "b" {
        if x == "b" {
            break
        }
    }
}
`

	pap := newStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	requireNodeExistsByName(t, pap, "a")
	requireNodeExistsByName(t, pap, "b")
	requireNodeMissingByName(t, pap, "c")
}

func TestBreakStatementToFormattedString(t *testing.T) {
	stmt := basicstmt.BreakStatement{}

	if got := stmt.ToFormattedString(0); got != "break" {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, "break")
	}
	if got := stmt.ToFormattedString(1); got != "    break" {
		t.Fatalf("ToFormattedString(1) = %q, want %q", got, "    break")
	}
}

func newStatementTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()

	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

func requireNodeExistsByName(t *testing.T, pap *util.TestPAP, name string) {
	t.Helper()

	exists, err := pap.Query().Graph().NodeExistsByName(name)
	if err != nil {
		t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
	}
	if !exists {
		t.Fatalf("expected node %q to exist", name)
	}
}

func requireNodeMissingByName(t *testing.T, pap *util.TestPAP, name string) {
	t.Helper()

	exists, err := pap.Query().Graph().NodeExistsByName(name)
	if err != nil {
		t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
	}
	if exists {
		t.Fatalf("expected node %q to not exist", name)
	}
}
