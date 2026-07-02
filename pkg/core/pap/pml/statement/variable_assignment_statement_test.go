package statement_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	literalexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	basicstmt "github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestVariableAssignmentStatementSuccess(t *testing.T) {
	stmt := basicstmt.NewVariableAssignmentStatement("a", false, literalexpr.NewStringLiteralExpression("test"))

	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	ctx, err := pmlcontext.NewExecutionContext(policyctx.UserNodeByID(0), pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	ctx.Scope().AddVariable("a", "a")

	if _, err := stmt.Execute(ctx, pap.PAP); err != nil {
		t.Fatalf("Execute(=) error = %v", err)
	}

	got, err := ctx.Scope().GetVariable("a")
	if err != nil {
		t.Fatalf("GetVariable(a) error = %v", err)
	}
	if got != "test" {
		t.Fatalf("GetVariable(a) after = %#v, want %q", got, "test")
	}

	stmt = basicstmt.NewVariableAssignmentStatement("a", true, literalexpr.NewStringLiteralExpression("test"))
	if _, err := stmt.Execute(ctx, pap.PAP); err != nil {
		t.Fatalf("Execute(+=) error = %v", err)
	}

	got, err = ctx.Scope().GetVariable("a")
	if err != nil {
		t.Fatalf("GetVariable(a) error = %v", err)
	}
	if got != "testtest" {
		t.Fatalf("GetVariable(a) after += %#v, want %q", got, "testtest")
	}
}

func TestVariableAssignmentStatementToFormattedString(t *testing.T) {
	stmt := basicstmt.NewVariableAssignmentStatement("a", true, literalexpr.NewStringLiteralExpression("test"))

	if got := stmt.ToFormattedString(0); got != `a += "test"` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `a += "test"`)
	}
	if got := stmt.ToFormattedString(1); got != `    a += "test"` {
		t.Fatalf("ToFormattedString(1) = %q, want %q", got, `    a += "test"`)
	}

	stmt = basicstmt.NewVariableAssignmentStatement("a", false, literalexpr.NewStringLiteralExpression("test"))
	if got := stmt.ToFormattedString(0); got != `a = "test"` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `a = "test"`)
	}
	if got := stmt.ToFormattedString(1); got != `    a = "test"` {
		t.Fatalf("ToFormattedString(1) = %q, want %q", got, `    a = "test"`)
	}
}
