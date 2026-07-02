package visitor

import (
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	expression "github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	literal "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
)

func TestBreakStmtVisitorSuccess(t *testing.T) {
	ctx := parseStatement(t, `
foreach x in ["a"] {
    break
}
`)
	visitorCtx := newVisitorContext(t)
	foreachCtx := ctx.BasicStatement().(*pmlantlr.BasicStatementContext).ForeachStatement().(*pmlantlr.ForeachStatementContext)

	stmt, err := NewForeachStmtVisitor(visitorCtx).VisitForeachStatement(foreachCtx)
	if err != nil {
		t.Fatalf("VisitForeachStatement() error = %v", err)
	}
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	expected := basic.NewForeachStatement(
		"x",
		"",
		literal.NewArrayLiteralExpression([]expression.Expression{literal.NewStringLiteralExpression("a")}, typepkg.STRING_TYPE),
		[]statement.PMLStatement{
			basic.BreakStatement{},
		},
	)
	if stmt.String() != expected.String() {
		t.Fatalf("statement = %q, want %q", stmt.String(), expected.String())
	}
}

func TestBreakStmtVisitorNotInForLoop(t *testing.T) {
	assertCompilationError(t, `
break
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		breakCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).BreakStatement().(*pmlantlr.BreakStatementContext)
		_, err := NewBreakStmtVisitor(visitorCtx).VisitBreakStatement(breakCtx)
		return err
	}, "break statement not in foreach")
}
