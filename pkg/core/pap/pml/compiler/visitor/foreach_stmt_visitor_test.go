package visitor

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	compilerpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	expression "github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	literal "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	pmlscope "github.com/jtejido/ngac/pkg/core/pap/pml/scope"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
)

func TestForeachStmtVisitorSuccess(t *testing.T) {
	ctx := parseStatement(t, `
foreach x in ["a", "b"] {}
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
		literal.NewArrayLiteralExpression([]expression.Expression{
			literal.NewStringLiteralExpression("a"),
			literal.NewStringLiteralExpression("b"),
		}, typepkg.STRING_TYPE),
		[]statement.PMLStatement{},
	)
	if stmt.String() != expected.String() {
		t.Fatalf("statement = %q, want %q", stmt.String(), expected.String())
	}

	ctx = parseStatement(t, `
foreach x, y in {"a": "b"} {}
`)
	visitorCtx = newVisitorContext(t)
	foreachCtx = ctx.BasicStatement().(*pmlantlr.BasicStatementContext).ForeachStatement().(*pmlantlr.ForeachStatementContext)

	stmt, err = NewForeachStmtVisitor(visitorCtx).VisitForeachStatement(foreachCtx)
	if err != nil {
		t.Fatalf("VisitForeachStatement() error = %v", err)
	}
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	expected = basic.NewForeachStatement(
		"x",
		"y",
		literal.NewMapLiteralExpression(
			map[expression.Expression]expression.Expression{
				literal.NewStringLiteralExpression("a"): literal.NewStringLiteralExpression("b"),
			},
			typepkg.STRING_TYPE,
			typepkg.STRING_TYPE,
		),
		[]statement.PMLStatement{},
	)
	if stmt.String() != expected.String() {
		t.Fatalf("statement = %q, want %q", stmt.String(), expected.String())
	}
}

func TestForeachStmtVisitorInvalidExpressions(t *testing.T) {
	assertCompilationError(t, `
foreach x in "a" {}
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		foreachCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).ForeachStatement().(*pmlantlr.ForeachStatementContext)
		_, err := NewForeachStmtVisitor(visitorCtx).VisitForeachStatement(foreachCtx)
		return err
	}, "expected expression type []any, got string")

	assertCompilationError(t, `
foreach x in {"a": "b"} {}
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		foreachCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).ForeachStatement().(*pmlantlr.ForeachStatementContext)
		_, err := NewForeachStmtVisitor(visitorCtx).VisitForeachStatement(foreachCtx)
		return err
	}, "expected expression type []any, got map[string]string")
}

func TestForeachStmtVisitorKeyValueOnArray(t *testing.T) {
	assertCompilationError(t, `
foreach x, y in ["a"] {}
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		foreachCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).ForeachStatement().(*pmlantlr.ForeachStatementContext)
		_, err := NewForeachStmtVisitor(visitorCtx).VisitForeachStatement(foreachCtx)
		return err
	}, "expected expression type map[any]any, got []string")
}

func TestForeachStmtVisitorIterVarDoesNotExists(t *testing.T) {
	assertCompilationError(t, `
foreach x in arr {}
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		foreachCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).ForeachStatement().(*pmlantlr.ForeachStatementContext)
		_, err := NewForeachStmtVisitor(visitorCtx).VisitForeachStatement(foreachCtx)
		return err
	}, "unknown variable 'arr' in scope")
}

func TestForeachStmtVisitorKeyValueVarsAlreadyExist(t *testing.T) {
	compileScope := newCompileScopeForVisitorTests(t)
	if err := compileScope.AddVariable("x", compilerpkg.NewVariable("x", typepkg.STRING_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(x) error = %v", err)
	}
	visitorCtx := pmlcontext.NewVisitorContext(compileScope)
	stmtCtx := parseStatement(t, `
foreach x in ["a"] {}
`)
	foreachCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).ForeachStatement().(*pmlantlr.ForeachStatementContext)
	if _, err := NewForeachStmtVisitor(visitorCtx).VisitForeachStatement(foreachCtx); err == nil {
		t.Fatal("VisitForeachStatement() error = nil, want variable already defined error")
	} else if got := err.Error(); got != "variable 'x' already defined in scope" {
		t.Fatalf("VisitForeachStatement() error = %q, want %q", got, "variable 'x' already defined in scope")
	}

	compileScope = newCompileScopeForVisitorTests(t)
	if err := compileScope.AddVariable("y", compilerpkg.NewVariable("y", typepkg.STRING_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(y) error = %v", err)
	}
	visitorCtx = pmlcontext.NewVisitorContext(compileScope)
	stmtCtx = parseStatement(t, `
foreach x, y in {"a": "b"} {}
`)
	foreachCtx = stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).ForeachStatement().(*pmlantlr.ForeachStatementContext)
	if _, err := NewForeachStmtVisitor(visitorCtx).VisitForeachStatement(foreachCtx); err == nil {
		t.Fatal("VisitForeachStatement() error = nil, want variable already defined error")
	} else if got := err.Error(); got != "variable 'y' already defined in scope" {
		t.Fatalf("VisitForeachStatement() error = %q, want %q", got, "variable 'y' already defined in scope")
	}
}

func TestForeachStmtVisitorKeyOnlyOnMapReturnsError(t *testing.T) {
	assertCompilationError(t, `
foreach x in {"a": "b"} {}
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		foreachCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).ForeachStatement().(*pmlantlr.ForeachStatementContext)
		_, err := NewForeachStmtVisitor(visitorCtx).VisitForeachStatement(foreachCtx)
		return err
	}, "expected expression type []any, got map[string]string")
}

func TestForeachStmtVisitorMultipleBodyStmtErrors(t *testing.T) {
	assertCompilationError(t, `
foreach x in ["a", "b"] {
    badOp1()
    badOp2()
}
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		foreachCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).ForeachStatement().(*pmlantlr.ForeachStatementContext)
		_, err := NewForeachStmtVisitor(visitorCtx).VisitForeachStatement(foreachCtx)
		return err
	}, "unknown operation 'badOp1' in scope", "unknown operation 'badOp2' in scope")
}

func TestForeachStmtVisitorKeyValueOnArrayReturnsError(t *testing.T) {
	assertCompilationError(t, `
foreach x, y in ["a", "b"] {}
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		foreachCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).ForeachStatement().(*pmlantlr.ForeachStatementContext)
		_, err := NewForeachStmtVisitor(visitorCtx).VisitForeachStatement(foreachCtx)
		return err
	}, "expected expression type map[any]any, got []string")
}

func newCompileScopeForVisitorTests(t *testing.T) *pmlscope.CompileScope {
	t.Helper()
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	compileScope, err := pmlscope.NewCompileScope(pap.PAP)
	if err != nil {
		t.Fatalf("NewCompileScope() error = %v", err)
	}
	return compileScope
}
