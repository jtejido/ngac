package statement_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	literalexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	basicstmt "github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestVariableDeclarationStatementSuccess(t *testing.T) {
	stmt1 := basicstmt.NewVariableDeclarationStatement([]basicstmt.VariableDeclaration{
		basicstmt.NewVariableDeclaration("a", literalexpr.NewStringLiteralExpression("a")),
		basicstmt.NewVariableDeclaration("b", literalexpr.NewStringLiteralExpression("b")),
	})
	stmt2 := basicstmt.NewVariableDeclarationStatement([]basicstmt.VariableDeclaration{
		basicstmt.NewVariableDeclaration("c", literalexpr.NewStringLiteralExpression("c")),
		basicstmt.NewVariableDeclaration("d", literalexpr.NewStringLiteralExpression("d")),
	})

	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	ctx, err := pmlcontext.NewExecutionContext(policyctx.UserNodeByID(0), pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	ctx.Scope().AddVariable("c", "123")

	if _, err := stmt1.Execute(ctx, pap.PAP); err != nil {
		t.Fatalf("stmt1.Execute() error = %v", err)
	}
	if _, err := stmt2.Execute(ctx, pap.PAP); err != nil {
		t.Fatalf("stmt2.Execute() error = %v", err)
	}

	assertScopeVariableEquals(t, ctx, "a", "a")
	assertScopeVariableEquals(t, ctx, "b", "b")
	assertScopeVariableEquals(t, ctx, "c", "c")
	assertScopeVariableEquals(t, ctx, "d", "d")
}

func TestVariableDeclarationStatementToFormattedString(t *testing.T) {
	stmt := basicstmt.NewVariableDeclarationStatement([]basicstmt.VariableDeclaration{
		basicstmt.NewVariableDeclaration("c", literalexpr.NewStringLiteralExpression("c")),
		basicstmt.NewVariableDeclaration("d", literalexpr.NewStringLiteralExpression("d")),
	})

	want0 := `var (
    c = "c"
    d = "d"
)`
	if got := stmt.ToFormattedString(0) + "\n"; got != want0+"\n" {
		t.Fatalf("ToFormattedString(0)+newline = %q, want %q", got, want0+"\n")
	}

	want1 := `    var (
        c = "c"
        d = "d"
    )
`
	if got := stmt.ToFormattedString(1) + "\n"; got != want1 {
		t.Fatalf("ToFormattedString(1)+newline = %q, want %q", got, want1)
	}
}

func assertScopeVariableEquals(t *testing.T, ctx *pmlcontext.ExecutionContext, name string, want any) {
	t.Helper()

	got, err := ctx.Scope().GetVariable(name)
	if err != nil {
		t.Fatalf("GetVariable(%s) error = %v", name, err)
	}
	if got != want {
		t.Fatalf("GetVariable(%s) = %#v, want %#v", name, got, want)
	}
}
